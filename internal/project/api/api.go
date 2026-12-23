package api

import (
	"github.com/meltus-bwire/openet/internal/project/internal/domain"
	"github.com/meltus-bwire/openet/internal/project/internal/service"
)

type Assignment = domain.Assignment
type Brief = domain.Brief
type Conversation = domain.Conversation
type Handoff = domain.Handoff
type Message = domain.Message
type Spec = domain.Spec
type ProjectSummary = domain.ProjectSummary
type RouteView = domain.RouteView
type State = domain.State
type Task = domain.Task

type Env = service.Env
type Project = service.Project

var Connect = service.Connect
var DemoWorkspace = service.DemoWorkspace
var Identity = service.Identity
var IdentityShort = service.IdentityShort
var OpenProject = service.OpenProject
var RemoveWorktree = service.RemoveWorktree
var SampleDiff = service.SampleDiff
var ShortTitle = service.ShortTitle
var Simulator = service.Simulator

const (
	StateQueued     = domain.StateQueued
	StateRunning    = domain.StateRunning
	StateReview     = domain.StateReview
	StateBlocked    = domain.StateBlocked
	StateDone       = domain.StateDone
	StateFailed     = domain.StateFailed
	StateCanceled   = domain.StateCanceled
	StateContinued  = domain.StateContinued
	HandoffLead     = domain.HandoffLead
	HandoffRelaying = domain.HandoffRelaying
	HandoffPlanning = domain.HandoffPlanning
	HandoffSent     = domain.HandoffSent
	HandoffAnswered = domain.HandoffAnswered
	HandoffProposed = domain.HandoffProposed
	HandoffError    = domain.HandoffError
	OfficeCTOID     = domain.OfficeCTOID
)
