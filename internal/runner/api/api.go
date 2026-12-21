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

type Shell = service.Shell

var HostShell = service.HostShell
var OpenShell = service.OpenShell

type Hosted = service.Hosted
type SessionHost = service.SessionHost

var LiveKey = service.LiveKey
