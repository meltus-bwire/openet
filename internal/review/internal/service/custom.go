package service

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/meltus-bwire/openet/internal/review/internal/domain"
	"github.com/meltus-bwire/openet/internal/review/internal/infrastructure"
	"github.com/meltus-bwire/openet/internal/shared"
)

var accountPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,38}$`)

func localReview(name string, local domain.LocalDefinition) (*domain.LocalReview, error) {
	format, known := formats[local.Format]
	if !known {
		return nil, fmt.Errorf("reviewer %q: format must be one of %s", name, strings.Join(slices.Sorted(maps.Keys(formats)), ", "))
	}
	if strings.TrimSpace(local.Executable) == "" || len(local.Arguments) > maximumArguments || len(local.SetupHint) > maximumMessageBytes {
		return nil, fmt.Errorf("reviewer %q: give an executable, up to %d arguments and a short setup hint", name, maximumArguments)
	}
	hint := local.SetupHint
	if hint == "" {
		hint = "install " + local.Executable + " and sign in to it"
	}
	arguments := slices.Clone(local.Arguments)
	return &domain.LocalReview{
		Executable: local.Executable,
		Arguments: func(base string) []string {
			filled := make([]string, len(arguments))
			for index, argument := range arguments {
				filled[index] = strings.ReplaceAll(argument, basePlaceholder, base)
			}
			return filled
		},
		Parse:     format(name),
		SetupHint: hint,
	}, nil
}

func customReviewer(definition domain.Definition) (domain.Reviewer, error) {
	name := strings.TrimSpace(definition.Name)
	if !shared.Valid(name, maximumNameCharacters) || strings.ContainsAny(name, "\r\n\t") {
		return domain.Reviewer{}, fmt.Errorf("reviewer %q: give a name of up to %d characters", definition.Name, maximumNameCharacters)
	}
	if len(definition.RequestComment) > maximumMessageBytes || strings.ContainsAny(definition.RequestComment, "\r\n") {
		return domain.Reviewer{}, fmt.Errorf("reviewer %q: the request comment must be one short line", name)
	}
	for _, account := range definition.Accounts {
		if !accountPattern.MatchString(account) {
			return domain.Reviewer{}, fmt.Errorf("reviewer %q: write GitHub accounts in lower case without the [bot] suffix", name)
		}
	}
	reviewer := domain.Reviewer{Name: name, Accounts: slices.Clone(definition.Accounts), RequestComment: definition.RequestComment}
	if definition.Local != nil {
		local, err := localReview(name, *definition.Local)
		if err != nil {
			return domain.Reviewer{}, err
		}
		reviewer.Local = local
	}
	if reviewer.Local == nil && len(reviewer.Accounts) == 0 {
		return domain.Reviewer{}, fmt.Errorf("reviewer %q: give a local command, GitHub accounts or both", name)
	}
	return reviewer, nil
}

// Register adds custom reviewers to the catalog.
// @param definitions the reviewers as written in a definitions file
// @returns an error, with nothing added, when the list is too long, a definition is invalid or
// a name is already taken.
func Register(definitions []domain.Definition) error {
	if len(definitions) > maximumDefinitions {
		return fmt.Errorf("define up to %d reviewers", maximumDefinitions)
	}
	added := make([]domain.Reviewer, 0, len(definitions))
	for _, definition := range definitions {
		reviewer, err := customReviewer(definition)
		if err != nil {
			return err
		}
		taken := func(other domain.Reviewer) bool { return strings.EqualFold(other.Name, reviewer.Name) }
		if slices.ContainsFunc(reviewers, taken) || slices.ContainsFunc(added, taken) {
			return fmt.Errorf("reviewer %q is already defined", reviewer.Name)
		}
		added = append(added, reviewer)
	}
	reviewers = append(reviewers, added...)
	return nil
}

// LoadReviewers reads a reviewer definitions file and adds its reviewers to the catalog.
// @param file the absolute path of a JSON array of reviewer definitions
// @returns an error when the file cannot be read or a definition is invalid.
func LoadReviewers(file string) error {
	definitions, err := infrastructure.ReadDefinitions(file)
	if err != nil {
		return err
	}
	if len(definitions) == 0 {
		return errors.New("the reviewers file defines no reviewers")
	}
	return Register(definitions)
}
