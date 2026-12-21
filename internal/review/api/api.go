package api

import (
	"github.com/meltus-bwire/openet/internal/review/internal/domain"
	"github.com/meltus-bwire/openet/internal/review/internal/infrastructure"
	"github.com/meltus-bwire/openet/internal/review/internal/service"
)

type Definition = domain.Definition
type Finding = domain.Finding
type LocalReview = domain.LocalReview
type Report = domain.Report
type Reviewer = domain.Reviewer
type ReviewerSummary = domain.ReviewerSummary

var InlineNotes = service.InlineNotes
var LoadReviewers = service.LoadReviewers
var LookupReviewer = service.LookupReviewer
var ReviewerMatches = service.ReviewerMatches
var Reviewers = service.Reviewers
var RunReview = infrastructure.RunReview

const (
	ReportRunning    = domain.ReportRunning
	ReportIncomplete = domain.ReportIncomplete
	ReportCompleted  = domain.ReportCompleted
	ReportSkipped    = domain.ReportSkipped
)
