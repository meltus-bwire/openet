package api

import (
	"github.com/meltus-bwire/openet/internal/provider/internal/domain"
	"github.com/meltus-bwire/openet/internal/provider/internal/service"
)

type Definition = domain.Definition
type Run = domain.Run
type Summary = domain.Summary
type Upstream = domain.Upstream

var All = service.All
var Lookup = service.Lookup
