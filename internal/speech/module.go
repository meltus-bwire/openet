package speech

import (
	"github.com/meltus-bwire/openet/internal/shared"
	"github.com/meltus-bwire/openet/internal/speech/internal/interfaces"
)

// SetupRoutes registers the speech endpoint on the app's router.
// @param router receives the route
// @param enabled true for a local project that is not a demo
func SetupRoutes(router *shared.Router, enabled bool) { interfaces.Endpoints(router, enabled) }
