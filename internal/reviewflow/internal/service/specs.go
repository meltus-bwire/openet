package service

import (
	"context"
	"strings"
	"unicode"

	forgeapi "github.com/meltus-bwire/openet/internal/forge/api"
	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	"github.com/meltus-bwire/openet/internal/shared"
)

type plannedSpec struct {
	message, branch, path, content, title string
	author                                int
}

// NextSpec publishes the technical spec of every accepted plan that is waiting for it,
// one after another in the background, each as a new file in a draft pull request, and
// records the pull request on the message that carries the plan.
// @param project the project whose accepted plans are checked
func NextSpec(project *projectapi.Project) {
	if project.Simulated || project.Closing || project.Failure != nil || !project.Workflow.Github || !project.Workflow.PlanSpecs {
		return
	}
	var planned []plannedSpec
	for _, message := range project.Messages {
		spec := message.Spec
		if spec == nil || !spec.Await {
			continue
		}
		spec.Await = false
		spec.Publishing = true
		name := slug(spec.Title)
		planned = append(planned, plannedSpec{
			message: message.ID,
			branch:  prefixSpecBranch + name + "-" + shared.Nonce()[:specBranchNonceCharacters],
			path:    project.Workflow.SpecsFolder() + "/" + name + specExtension,
			content: "# " + spec.Title + "\n\n" + spec.Body + "\n",
			title:   "Spec: " + spec.Title,
			author:  message.Agent,
		})
	}
	if len(planned) == 0 {
		return
	}
	root := project.Root
	project.Workers.Add(1)
	go func() {
		defer project.Workers.Done()
		for _, spec := range planned {
			ctx, cancel := context.WithTimeout(context.Background(), PublishLimit)
			url, failure := forgeapi.PublishDocument(ctx, root, spec.branch, spec.path, spec.content, spec.title, specPullBody)
			cancel()
			project.Mu.Lock()
			recordSpec(project, spec, url, failure)
			if project.Save() == nil {
				project.Schedule()
			}
			project.Mu.Unlock()
		}
	}()
}

func recordSpec(project *projectapi.Project, planned plannedSpec, url string, failure error) {
	message := project.Message(planned.message)
	if message == nil || message.Spec == nil {
		return
	}
	message.Spec.Publishing = false
	if failure != nil {
		message.Spec.Note = shared.Limit(failure.Error(), maximumSpecNoteBytes)
		project.Event(planned.author, "Spec publishing failed · "+planned.path+" · "+message.Spec.Note)
		return
	}
	message.Spec.URL = url
	project.Event(planned.author, "Published the technical spec "+planned.path+" as a draft pull request")
}

func slug(title string) string {
	var name strings.Builder
	for _, letter := range strings.ToLower(title) {
		switch {
		case letter <= unicode.MaxASCII && (unicode.IsLetter(letter) || unicode.IsDigit(letter)):
			name.WriteRune(letter)
		case name.Len() > 0 && !strings.HasSuffix(name.String(), "-"):
			name.WriteRune('-')
		}
		if name.Len() >= maximumSlugCharacters {
			break
		}
	}
	if text := strings.Trim(name.String(), "-"); text != "" {
		return text
	}
	return slugFallback
}
