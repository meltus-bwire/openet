package api

import (
	"github.com/meltus-bwire/openet/internal/terminal/internal/service"
)

type Registry = service.Registry
type Request = service.Request
type Session = service.Session

var AgentShell = service.AgentShell
var HostShell = service.HostShell
var NewRegistry = service.NewRegistry
