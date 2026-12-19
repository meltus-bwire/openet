package api

import (
	"github.com/meltus-bwire/openet/internal/runner/internal/infrastructure"
	"github.com/meltus-bwire/openet/internal/runner/internal/service"
)

var BuildRunner = service.BuildRunner
var DiagnoseDocker = service.DiagnoseDocker

const ReplyMinutes = service.ReplyMinutes

var RunAdapter = service.RunAdapter

type Runner = service.Runner

const SBXReady = service.SBXReady

var TakeSecrets = infrastructure.TakeSecrets
