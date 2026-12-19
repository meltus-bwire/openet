package main

import "testing"

func TestNextVersionFollowsConventionalCommits(test *testing.T) {
	for _, tc := range []struct {
		name     string
		previous string
		messages []string
		want     string
	}{
		{"fix raises patch", "v1.4.2", []string{"fix(runner): stop duplicate cleanup\n\nBody."}, "1.4.3"},
		{"perf raises patch", "1.4.2", []string{"perf: cache the roster"}, "1.4.3"},
		{"feat raises minor", "v1.4.2", []string{"fix: one", "feat(stack): scan Gradle"}, "1.5.0"},
		{"bang raises major", "v1.4.2", []string{"feat(api)!: rename the header"}, "2.0.0"},
		{"footer raises major", "v1.4.2", []string{"refactor: split state\n\nBody.\n\nBREAKING CHANGE: state format 3"}, "2.0.0"},
		{"breaking before 1.0 raises minor", "v0.6.1", []string{"feat!: rename the header"}, "0.7.0"},
		{"chores release nothing", "v1.4.2", []string{"chore: tidy", "docs: explain tiers", "test: cover polling", "Merge branch main"}, ""},
		{"non-conventional releases nothing", "v1.4.2", []string{"Add a feature", "feature: add thing"}, ""},
		{"no commits release nothing", "v1.4.2", []string{""}, ""},
	} {
		test.Run(tc.name, func(otherTest *testing.T) {
			got, err := nextVersion(tc.previous, tc.messages)
			if err != nil || got != tc.want {
				otherTest.Fatalf("got %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}

func TestNextVersionRejectsAMalformedPreviousVersion(test *testing.T) {
	if _, err := nextVersion("latest", []string{"feat: add"}); err == nil {
		test.Fatal("accepted a previous version that is not semantic")
	}
}
