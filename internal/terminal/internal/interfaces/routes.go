package interfaces

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	"github.com/meltus-bwire/openet/internal/shared"
	"github.com/meltus-bwire/openet/internal/terminal/internal/service"
)

type endpoints struct {
	registry  *service.Registry
	projectOf func(*http.Request) *projectapi.Project
	enabled   bool
}

type command struct {
	ID      string `json:"id"`
	Agent   int    `json:"agent"`
	Folder  string `json:"folder"`
	Data    string `json:"data"`
	Columns int    `json:"columns"`
	Rows    int    `json:"rows"`
	Fresh   bool   `json:"fresh"`
	Live    bool   `json:"live"`
}

func (endpoints endpoints) read(writer http.ResponseWriter, request *http.Request) (command, bool) {
	var received command
	if !endpoints.enabled {
		shared.Reply(writer, http.StatusNotFound, errors.New("shells need a local project"))
		return received, false
	}
	request.Body = http.MaxBytesReader(writer, request.Body, maximumRequestBytes)
	if !strings.HasPrefix(request.Header.Get(headerContentType), prefixApplicationJson) || json.NewDecoder(request.Body).Decode(&received) != nil {
		shared.Reply(writer, http.StatusBadRequest, errors.New("invalid terminal request"))
		return received, false
	}
	return received, true
}

func (endpoints endpoints) session(writer http.ResponseWriter, id string) *service.Session {
	session := endpoints.registry.Find(id)
	if session == nil {
		shared.Reply(writer, http.StatusNotFound, errors.New("this shell has closed. Open a new one"))
	}
	return session
}

func (endpoints endpoints) open(writer http.ResponseWriter, request *http.Request) {
	received, valid := endpoints.read(writer, request)
	if !valid {
		return
	}
	project := endpoints.projectOf(request)
	if received.Agent != 0 && !received.Fresh {
		session, err := endpoints.registry.LiveSession(project, received.Agent)
		if err != nil && received.Live {
			shared.Reply(writer, http.StatusBadRequest, err)
			return
		}
		if err != nil {
			endpoints.shell(writer, request, project, received)
			return
		}
		_ = session.Resize(received.Columns, received.Rows)
		shared.Reply(writer, http.StatusOK, map[string]any{keyID: session.ID, keyTitle: session.Title, keyLive: true})
		return
	}
	endpoints.shell(writer, request, project, received)
}

func (endpoints endpoints) shell(writer http.ResponseWriter, request *http.Request, project *projectapi.Project, received command) {
	var wanted service.Request
	var err error
	if received.Agent != 0 {
		wanted, err = service.AgentShell(request.Context(), project, received.Agent)
	} else {
		wanted, err = service.HostShell(project, received.Folder)
	}
	if err != nil {
		shared.Reply(writer, http.StatusBadRequest, err)
		return
	}
	session, err := endpoints.registry.Open(wanted, received.Columns, received.Rows, received.Fresh)
	if err != nil {
		shared.Reply(writer, http.StatusBadRequest, err)
		return
	}
	shared.Reply(writer, http.StatusOK, map[string]string{keyID: session.ID, keyTitle: session.Title})
}

func (endpoints endpoints) input(writer http.ResponseWriter, request *http.Request) {
	received, valid := endpoints.read(writer, request)
	if !valid {
		return
	}
	session := endpoints.session(writer, received.ID)
	if session == nil {
		return
	}
	if err := session.Type([]byte(received.Data)); err != nil {
		shared.Reply(writer, http.StatusBadRequest, errors.New("this shell has closed. Open a new one"))
		return
	}
	shared.Reply(writer, http.StatusOK, map[string]bool{keyOk: true})
}

func (endpoints endpoints) resize(writer http.ResponseWriter, request *http.Request) {
	received, valid := endpoints.read(writer, request)
	if !valid {
		return
	}
	session := endpoints.session(writer, received.ID)
	if session == nil {
		return
	}
	_ = session.Resize(received.Columns, received.Rows)
	shared.Reply(writer, http.StatusOK, map[string]bool{keyOk: true})
}

func (endpoints endpoints) finish(writer http.ResponseWriter, request *http.Request) {
	received, valid := endpoints.read(writer, request)
	if !valid {
		return
	}
	session := endpoints.session(writer, received.ID)
	if session == nil {
		return
	}
	if !session.Live() {
		shared.Reply(writer, http.StatusBadRequest, errors.New("only an agent's interactive run can be finished"))
		return
	}
	session.Finish()
	shared.Reply(writer, http.StatusOK, map[string]bool{keyOk: true})
}

func (endpoints endpoints) close(writer http.ResponseWriter, request *http.Request) {
	received, valid := endpoints.read(writer, request)
	if !valid {
		return
	}
	endpoints.registry.End(received.ID)
	shared.Reply(writer, http.StatusOK, map[string]bool{keyOk: true})
}

func (endpoints endpoints) stream(writer http.ResponseWriter, request *http.Request) {
	if !endpoints.enabled {
		shared.Reply(writer, http.StatusNotFound, errors.New("shells need a local project"))
		return
	}
	session := endpoints.session(writer, strings.TrimPrefix(request.URL.Path, "/api/terminal/stream/"))
	if session == nil {
		return
	}
	shared.AllowSlowReply(writer, streamLimitHours*time.Hour)
	writer.Header().Set(headerContentType, mediaTypeStream)
	writer.WriteHeader(http.StatusOK)
	controller := http.NewResponseController(writer)
	_ = controller.Flush()
	offset := int64(oldestOutput)
	for {
		data, next, ended, more := session.Read(offset)
		offset = next
		if len(data) > 0 {
			if _, err := writer.Write(data); err != nil {
				return
			}
			_ = controller.Flush()
			continue
		}
		if ended {
			return
		}
		select {
		case <-more:
		case <-request.Context().Done():
			return
		}
	}
}

// Endpoints registers the terminal routes on a router.
// @param router receives the routes
// @param registry holds the shell sessions the routes act on
// @param projectOf finds the project a request is made for
// @param enabled false to make every route answer 404
func Endpoints(router *shared.Router, registry *service.Registry, projectOf func(*http.Request) *projectapi.Project, enabled bool) {
	current := endpoints{registry: registry, projectOf: projectOf, enabled: enabled}
	router.Handle(http.MethodPost, "/api/terminal/open", openRoute, current.open)
	router.Handle(http.MethodPost, "/api/terminal/input", inputRoute, current.input)
	router.Handle(http.MethodPost, "/api/terminal/resize", resizeRoute, current.resize)
	router.Handle(http.MethodPost, "/api/terminal/finish", finishRoute, current.finish)
	router.Handle(http.MethodPost, "/api/terminal/close", closeRoute, current.close)
	router.Handle(http.MethodGet, "/api/terminal/stream/", streamRoute, current.stream)
}
