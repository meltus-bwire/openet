package api

import (
	"github.com/meltus-bwire/openet/internal/environment/internal/domain"
	"github.com/meltus-bwire/openet/internal/environment/internal/service"
)

type Definition = domain.Definition
type Network = domain.Network

const DefaultID = service.DefaultID

var All = service.All
var Lookup = service.Lookup
