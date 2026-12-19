package api

import (
	"github.com/meltus-bwire/openet/internal/stack/internal/domain"
	"github.com/meltus-bwire/openet/internal/stack/internal/infrastructure"
	"github.com/meltus-bwire/openet/internal/stack/internal/service"
)

type Binding = domain.Binding
type Discovery = service.Discovery

var Markdown = domain.Markdown
var Scan = infrastructure.Scan

type Technology = domain.Technology
