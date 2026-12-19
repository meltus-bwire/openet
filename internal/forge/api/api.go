package api

import (
	"github.com/meltus-bwire/openet/internal/forge/internal/domain"
	"github.com/meltus-bwire/openet/internal/forge/internal/infrastructure"
)

var InlineComments = infrastructure.InlineComments
var ListPulls = infrastructure.ListPulls
var PublishBranch = infrastructure.PublishBranch

type Pull = domain.Pull

var RequestReview = infrastructure.RequestReview

type Workflow = domain.Workflow

const (
	PullOpen   = domain.PullOpen
	PullMerged = domain.PullMerged
)
