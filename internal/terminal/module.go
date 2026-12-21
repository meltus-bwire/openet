package terminal

import (
	"net/http"

	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	"github.com/meltus-bwire/openet/internal/shared"
	"github.com/meltus-bwire/openet/internal/terminal/internal/interfaces"
	"github.com/meltus-bwire/openet/internal/terminal/internal/service"
)

// SetupRoutes registers the interactive shell endpoints on the app's router.
// @param router receives the routes
// @param registry holds the shell sessions, shared with the runner for interactive runs
// @param projectOf finds the project a request is made for
// @param enabled true for a local project that is not a demo
func SetupRoutes(router *shared.Router, registry *service.Registry, projectOf func(*http.Request) *projectapi.Project, enabled bool) {
	interfaces.Endpoints(router, registry, projectOf, enabled)
}
