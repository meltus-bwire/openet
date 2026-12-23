package api

import (
	"github.com/meltus-bwire/openet/internal/forge/internal/domain"
	"github.com/meltus-bwire/openet/internal/forge/internal/infrastructure"
)

var CreateIssue = infrastructure.CreateIssue
var InlineComments = infrastructure.InlineComments
var ListPulls = infrastructure.ListPulls
var PublishDocument = infrastructure.PublishDocument
var PublishBranch = infrastructure.PublishBranch
var Viewer = infrastructure.Viewer

type Pull = domain.Pull
type PullData = domain.PullData
type Remark = domain.Remark

var RequestReview = infrastructure.RequestReview

type Workflow = domain.Workflow

const (
	PullOpen   = domain.PullOpen
	PullMerged = domain.PullMerged
)
