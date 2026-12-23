package service

import (
	"bufio"
	"encoding/json"
	"strings"

	"github.com/meltus-bwire/openet/internal/review/internal/domain"
	"github.com/meltus-bwire/openet/internal/shared"
)

// ParseReview turns the output of the CodeRabbit CLI into a report.
// @param data the captured output, one JSON event per line
// @param runErr the error from running the CLI
// @returns the report with up to 60 findings, marked Completed only when the CLI reported
// success.
func ParseReview(data string, runErr error) domain.Report {
	report := domain.Report{Status: domain.ReportIncomplete}
	scan := bufio.NewScanner(strings.NewReader(data))
	scan.Buffer(nil, 1<<mebibyteShift)
	var complete, failed, skipped bool
	for scan.Scan() {
		var ev struct {
			Type, Status, Outcome, Title, Severity, FileName, Comment, CodegenInstructions, Message string
			StartLine, EndLine, UnreviewedFileCount                                                 int
			Reused                                                                                  bool
		}
		if json.Unmarshal(scan.Bytes(), &ev) != nil {
			failed = true
			continue
		}
		switch ev.Type {
		case typeFinding:
			body := ev.Comment
			if body == "" {
				body = ev.CodegenInstructions
			}
			if ev.Title != "" {
				body = strings.TrimSpace(ev.Title + "\n" + body)
			}
			if len(report.Items) < minimumItemsLength {
				report.Items = append(report.Items, domain.Finding{Author: authorCodeRabbit, Path: shared.Limit(ev.FileName, maximumFileNameBytes), Line: max(0, ev.StartLine), Severity: shared.Limit(ev.Severity, maximumSeverityBytes), Body: shared.Limit(body, maximumBodyBytes)})
			} else {
				failed = true
				report.Message = "Showing the first 60 findings."
			}
		case typeError:
			failed = true
			report.Message = shared.Limit(ev.Message, maximumMessageBytes)
		case typeComplete:
			complete = true
			skipped = ev.Status == statusReviewSkipped
			failed = failed || ev.Outcome == outcomeFailed || ev.UnreviewedFileCount > 0 || ev.Status == statusReviewFailed
			if report.Message == "" {
				report.Message = shared.Limit(ev.Message, maximumMessageBytes)
			}
			if ev.Reused {
				report.Message = "Reused review. " + report.Message
			}
		}
	}
	if !failed && complete && scan.Err() == nil && runErr == nil {
		report.Status = domain.ReportCompleted
		if skipped {
			report.Status = domain.ReportSkipped
		}
	} else if report.Message == "" {
		report.Message = "Review incomplete. Check CodeRabbit authentication, connectivity and CLI version."
	}
	return report
}

// InlineNotes extracts the review comments that apply to one commit from paginated GitHub
// review comments, each with its GitHub ID. GitHub carries an older comment forward to a
// newer commit when its line is unchanged, so the same ID can appear for several commits.
// @param raw the JSON array of pages
// @param commit the commit to keep comments for
// @returns up to 60 findings, and an error when raw cannot be decoded.
func InlineNotes(raw, commit string) ([]domain.Finding, error) {
	var pages [][]struct {
		User             struct{ Login string }
		Body, Path, Side string
		Line             int
		ID               int64
		Commit           string `json:"commit_id"`
	}
	if err := json.Unmarshal([]byte(raw), &pages); err != nil {
		return nil, err
	}
	var findings []domain.Finding
	for _, page := range pages {
		for _, entry := range page {
			body := shared.Plain(entry.Body)
			if entry.Commit != commit || entry.Line < 1 || body == "" {
				continue
			}
			findings = append(findings, domain.Finding{ID: entry.ID, Author: entry.User.Login, Path: shared.Limit(entry.Path, maximumPathBytes), Line: entry.Line, Body: shared.Limit(body, maximumBodyBytes), Side: entry.Side})
			if len(findings) >= maximumFindingsLength {
				return findings, nil
			}
		}
	}
	return findings, nil
}
