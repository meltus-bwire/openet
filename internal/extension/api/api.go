package api

import (
	"github.com/meltus-bwire/openet/internal/extension/internal/domain"
	"github.com/meltus-bwire/openet/internal/extension/internal/infrastructure"
)

type Extension = domain.Extension

var IDPattern = domain.IDPattern
var Load = infrastructure.Load

type Registry = domain.Registry
