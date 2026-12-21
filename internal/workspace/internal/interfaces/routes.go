package interfaces

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	tasksapi "github.com/meltus-bwire/openet/internal/tasks/api"

	"github.com/meltus-bwire/openet/internal/shared"
	"github.com/meltus-bwire/openet/internal/workspace/internal/domain"
	"github.com/meltus-bwire/openet/internal/workspace/internal/service"
)

const (
	success    = 200
	badRequest = 400
)

type projectKey struct{}

// WithProject attaches a project to a request.
// @param request the incoming request
// @param project the caller's project
// @returns a copy of the request that carries the project.
func WithProject(request *http.Request, project *projectapi.Project) *http.Request {
	return request.WithContext(context.WithValue(request.Context(), projectKey{}, project))
}

// ProjectOf reads the project attached to a request.
// @param request the incoming request
// @returns the caller's project, or nil when none was attached.
func ProjectOf(request *http.Request) *projectapi.Project {
	project, _ := request.Context().Value(projectKey{}).(*projectapi.Project)
	return project
}

type endpoints struct{ downloads bool }

func (endpoints endpoints) discover(writer http.ResponseWriter, request *http.Request) {
	discovery, err := service.Discover(ProjectOf(request), request.Context())
	if err != nil {
		shared.Reply(writer, http.StatusBadRequest, err)
		return
	}
	shared.Reply(writer, http.StatusOK, discovery)
}

func (endpoints endpoints) extension(writer http.ResponseWriter, request *http.Request) {
	var entry struct {
		ID, Task, Commit string
		Confirm          bool
	}
	if !strings.HasPrefix(request.Header.Get(headerContentType), prefixApplicationJson) || json.NewDecoder(http.MaxBytesReader(writer, request.Body, maximumExtensionRequestBytes)).Decode(&entry) != nil || !entry.Confirm {
		shared.Reply(writer, http.StatusBadRequest, errors.New("confirm a local adapter action"))
		return
	}
	shared.AllowSlowReply(writer, service.ExtensionLimit+time.Minute)
	result, err := service.RunExtension(ProjectOf(request), request.Context(), entry.ID, entry.Task, entry.Commit)
	if err != nil {
		shared.Reply(writer, http.StatusBadRequest, err)
		return
	}
	shared.Reply(writer, http.StatusOK, map[string]string{keyResult: result})
}

func (endpoints endpoints) action(writer http.ResponseWriter, request *http.Request) {
	project := ProjectOf(request)
	request.Body = http.MaxBytesReader(writer, request.Body, maximumActionRequestBytes)
	var command domain.Command
	if !strings.HasPrefix(request.Header.Get(headerContentType), prefixApplicationJson) || json.NewDecoder(request.Body).Decode(&command) != nil {
		shared.Reply(writer, http.StatusBadRequest, errors.New("invalid request"))
		return
	}
	if budget := service.ReplyBudget(command.Action); budget > 0 {
		shared.AllowSlowReply(writer, budget)
	}
	id, err := service.Apply(project, request.Context(), command)
	if err != nil {
		shared.Reply(writer, badRequest, err)
		return
	}
	if service.Acknowledges(command.Action) {
		shared.Reply(writer, success, map[string]any{keyOk: true})
		return
	}
	shared.Reply(writer, success, map[string]any{keyId: id})
}

func (endpoints endpoints) live(writer http.ResponseWriter, request *http.Request) {
	patch, err := tasksapi.Live(ProjectOf(request), request.Context(), strings.TrimPrefix(request.URL.Path, "/api/live/"))
	if err != nil {
		shared.Reply(writer, http.StatusBadRequest, err)
		return
	}
	shared.Reply(writer, http.StatusOK, map[string]string{keyDiff: patch})
}

func (endpoints endpoints) state(writer http.ResponseWriter, request *http.Request) {
	values := request.URL.Query()
	body, status, err := service.Poll(ProjectOf(request), request.Context(), values.Get(headerV), values.Get(headerWait) == waitRequested, endpoints.downloads, values.Get(headerBrand), values.Get(headerRoster))
	switch {
	case status == 0:
	case status == expectedStatus:
		writer.Header().Set(headerContentType, shared.MediaTypeJSON)
		writer.Write(body)
	case err != nil:
		shared.Reply(writer, status, err)
	default:
		shared.Reply(writer, status, nil)
	}
}

func (endpoints endpoints) stack(writer http.ResponseWriter, request *http.Request) {
	shared.Reply(writer, http.StatusOK, service.StackView(ProjectOf(request)))
}

func (endpoints endpoints) context(writer http.ResponseWriter, request *http.Request) {
	names, err := service.ContextNames(ProjectOf(request))
	if err != nil {
		shared.Reply(writer, http.StatusBadRequest, err)
		return
	}
	shared.Reply(writer, http.StatusOK, map[string]any{keyNames: names})
}

func (endpoints endpoints) task(writer http.ResponseWriter, request *http.Request) {
	task, ok := service.TaskDetails(ProjectOf(request), strings.TrimPrefix(request.URL.Path, "/api/tasks/"))
	if !ok {
		shared.Reply(writer, http.StatusNotFound, errors.New("unknown resource"))
		return
	}
	shared.Reply(writer, http.StatusOK, task)
}

// Endpoints registers the dashboard routes on a router.
// @param router receives the routes
// @param downloads true when release archives are served
func Endpoints(router *shared.Router, downloads bool) {
	currentEndpoints := endpoints{downloads}
	router.Handle(http.MethodGet, "/api/discover", discoverRoute, currentEndpoints.discover)
	router.Handle(http.MethodPost, "/api/extension", extensionRoute, currentEndpoints.extension)
	router.Handle(http.MethodPost, "/api/action", actionRoute, currentEndpoints.action)
	router.Handle(http.MethodGet, "/api/live/", liveRoute, currentEndpoints.live)
	router.Handle(http.MethodGet, "/api/state", stateRoute, currentEndpoints.state)
	router.Handle(http.MethodGet, "/api/stack", stackRoute, currentEndpoints.stack)
	router.Handle(http.MethodGet, "/api/context", contextRoute, currentEndpoints.context)
	router.Handle(http.MethodGet, "/api/tasks/", taskRoute, currentEndpoints.task)
}
