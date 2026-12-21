package app

import (
	"crypto/subtle"
	"errors"
	"io/fs"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/meltus-bwire/openet"
	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	"github.com/meltus-bwire/openet/internal/shared"
	"github.com/meltus-bwire/openet/internal/speech"
	"github.com/meltus-bwire/openet/internal/terminal"
	terminalapi "github.com/meltus-bwire/openet/internal/terminal/api"
	"github.com/meltus-bwire/openet/internal/workspace"
)

type server struct {
	env                    *projectapi.Env
	project                *projectapi.Project
	host, token, downloads string
	mu                     sync.Mutex
	sessions               map[string]*projectapi.Project
	order                  []string
	terminals              *terminalapi.Registry
}

var packages = regexp.MustCompile(`^openet-(source|(linux|windows|darwin)-(arm64|amd64))\.zip$`)

func (server *server) lookup(request *http.Request) *projectapi.Project {
	project := server.session(request)
	if project == nil {
		return nil
	}
	return project.Select(request.Header.Get(headerXProject))
}
func (server *server) session(request *http.Request) *projectapi.Project {
	key := request.Header.Get(headerXOpenet)
	if server.project != nil {
		if subtle.ConstantTimeCompare([]byte(key), []byte(server.token)) != 1 {
			return nil
		}
		return server.project
	}
	if !shared.KeyPattern.MatchString(key) {
		return nil
	}
	sample := request.Header.Get(headerXTeam) != customTeam
	if sample {
		key += keySample
	}
	server.mu.Lock()
	defer server.mu.Unlock()
	if otherProject := server.sessions[key]; otherProject != nil {
		return otherProject
	}
	if len(server.order) >= maximumOrderLength {
		victim := server.order[0]
		server.order = server.order[1:]
		old := server.sessions[victim]
		delete(server.sessions, victim)
		go old.CloseWorkspace()
	}
	server.sessions[key] = projectapi.DemoWorkspace(server.env, sample)
	server.order = append(server.order, key)
	return server.sessions[key]
}

func (server *server) routes() *shared.Router {
	router := &shared.Router{}
	workspace.SetupRoutes(router, server.downloads != "")
	local := server.project != nil && !server.project.Demo()
	speech.SetupRoutes(router, local)
	if server.terminals == nil {
		server.terminals = terminalapi.NewRegistry()
	}
	terminal.SetupRoutes(router, server.terminals, workspace.ProjectOf, local)
	return router
}

func (server *server) handler() http.Handler {
	sub, _ := fs.Sub(openet.Web, assetFolder)
	files := http.FileServerFS(sub)
	api := server.routes()
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		header := writer.Header()
		header.Set(headerXContentTypeOptions, noSniffing)
		header.Set(headerCacheControl, noStore)
		header.Set(headerReferrerPolicy, noReferrer)
		policy := "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; object-src 'none'; base-uri 'none'"
		if server.project != nil {
			if request.Host != server.host || (request.Header.Get(headerOrigin) != "" && request.Header.Get(headerOrigin) != httpScheme+server.host) {
				http.Error(writer, "local access only", http.StatusForbidden)
				return
			}
			policy += "; frame-ancestors 'none'"
		}
		header.Set(headerContentSecurityPolicy, policy)
		if strings.HasPrefix(request.URL.Path, "/api/") {
			otherProject := server.lookup(request)
			if otherProject == nil {
				shared.Reply(writer, http.StatusForbidden, errors.New("reopen the complete URL printed by Openet"))
				return
			}
			api.ServeHTTP(writer, workspace.WithProject(request, otherProject))
			return
		}
		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		name := strings.TrimPrefix(request.URL.Path, "/")
		if server.downloads != "" && (packages.MatchString(name) || name == nameSHA256SUMSTxt) {
			header.Set(headerContentDisposition, "attachment; filename="+name)
			http.ServeFile(writer, request, filepath.Join(server.downloads, name))
			return
		}
		switch filepath.Ext(name) {
		case ".mp3":
			header.Set(headerContentType, mediaTypeMPEG)
		case ".webp":
			header.Set(headerContentType, mediaTypeWebP)
		case ".js":
			header.Set(headerContentType, "text/javascript; charset=utf-8")
		case ".css":
			header.Set(headerContentType, "text/css; charset=utf-8")
		}
		files.ServeHTTP(writer, request)
	})
}
