package service

import (
	"strings"
	"testing"
)

const planWithSpec = `{"reply":"Plan ready","tasks":[{"agent":2,"title":"Implement"}],"spec":{"title":" Notes:\n first version ","body":"## Goal\nKeep notes.\n"}}`

func TestSpecIsReadOnlyWhenTheLeadWasAskedForOne(test *testing.T) {
	reply, plan, spec := ParsePlan(planWithSpec, []int{2}, true)
	if reply != "Plan ready" || len(plan) != 1 || spec == nil || spec.Title != "Notes: first version" || spec.Body != "## Goal\nKeep notes." {
		test.Fatalf("reply=%q plan=%v spec=%+v", reply, plan, spec)
	}
	if _, tasks, unasked := ParsePlan(planWithSpec, []int{2}, false); len(tasks) != 1 || unasked != nil {
		test.Fatalf("a spec nobody asked for was kept: %+v", unasked)
	}
}

func TestSpecIsDroppedWithoutTasksOrWhenBlankOrTooLong(test *testing.T) {
	for name, text := range map[string]string{
		"no tasks":   `{"reply":"Hello","tasks":[],"spec":{"title":"Notes","body":"Text"}}`,
		"blank body": `{"reply":"Plan","tasks":[{"agent":2,"title":"Implement"}],"spec":{"title":"Notes","body":" "}}`,
		"long body":  `{"reply":"Plan","tasks":[{"agent":2,"title":"Implement"}],"spec":{"title":"Notes","body":"` + strings.Repeat("a", maximumSpecCharacters+1) + `"}}`,
		"no spec":    `{"reply":"Plan","tasks":[{"agent":2,"title":"Implement"}]}`,
	} {
		if reply, _, spec := ParsePlan(text, []int{2}, true); spec != nil || strings.HasPrefix(reply, "{") {
			test.Fatalf("%s: reply=%q spec=%+v", name, reply, spec)
		}
	}
}
