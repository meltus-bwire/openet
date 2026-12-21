package workspace

import (
	"net/http"

	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	"github.com/meltus-bwire/openet/internal/shared"
	"github.com/meltus-bwire/openet/internal/workspace/internal/interfaces"
)

// SetupRoutes registers the dashboard API on the app's router.
// @param router receives the routes
// @param downloads true when release archives are served
func SetupRoutes(router *shared.Router, downloads bool) { interfaces.Endpoints(router, downloads) }

// ProjectOf reads the project attached to a request.
// @param request the incoming request
// @returns the caller's project, or nil when none was attached.
func ProjectOf(request *http.Request) *projectapi.Project { return interfaces.ProjectOf(request) }

// WithProject attaches the authenticated caller's project to a request.
// @param request the incoming request
// @param project the caller's project
// @returns a copy of the request that carries the project.
func WithProject(request *http.Request, project *projectapi.Project) *http.Request {
	return interfaces.WithProject(request, project)
}
