package service

import (
	"strings"
	"testing"

	projectapi "github.com/meltus-bwire/openet/internal/project/api"
)

func TestSlugIsASafeFileName(test *testing.T) {
	for title, want := range map[string]string{
		"Notes: a first version!":   "notes-a-first-version",
		"  ../../etc/passwd  ":      "etc-passwd",
		"Ünïcödé":                   "n-c-d",
		"!!!":                       "spec",
		strings.Repeat("ab ", 40):   strings.TrimSuffix(strings.Repeat("ab-", 20), "-"),
		"C:\\Windows\\system32.dll": "c-windows-system32-dll",
	} {
		if got := slug(title); got != want {
			test.Fatalf("slug(%q) = %q, want %q", title, got, want)
		}
	}
}

func TestIssueTextLinksToThePublishedSpec(test *testing.T) {
	task := &projectapi.Task{ID: "BC-101"}
	task.Details = "Add the notes file."
	plain := issueBody(task, &projectapi.Spec{Title: "Notes"})
	linked := issueBody(task, &projectapi.Spec{Title: "Notes", URL: "https://github.com/acme/app/pull/9"})
	if strings.Contains(plain, "Technical spec") || !strings.HasSuffix(linked, "Technical spec: https://github.com/acme/app/pull/9") || !strings.HasPrefix(linked, "Add the notes file.") {
		test.Fatalf("plain=%q linked=%q", plain, linked)
	}
}
