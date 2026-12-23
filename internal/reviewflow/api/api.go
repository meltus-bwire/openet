package api

import (
	"github.com/meltus-bwire/openet/internal/reviewflow/internal/service"
)

var Github = service.Github
var NextIssue = service.NextIssue
var NextPublish = service.NextPublish
var NextSpec = service.NextSpec
var NextReview = service.NextReview
var ReviewCLI = service.ReviewCLI
var ReviewStatus = service.ReviewStatus

const PublishLimit = service.PublishLimit
