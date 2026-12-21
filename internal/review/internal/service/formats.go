package service

import (
	"encoding/json"
	"net/url"
	"strings"

	"github.com/meltus-bwire/openet/internal/review/internal/domain"
	"github.com/meltus-bwire/openet/internal/shared"
)

var formats = map[string]func(reviewer string) func(output string, runErr error) domain.Report{
	"text":  textFormat,
	"sarif": sarifFormat,
}

func textFormat(reviewer string) func(string, error) domain.Report {
	return func(output string, runErr error) domain.Report {
		output = strings.TrimSpace(output)
		switch {
		case runErr == nil:
			message := noFindingsMessage
			if output != "" {
				message = shared.Limit(output, maximumMessageBytes)
			}
			return domain.Report{Status: domain.ReportCompleted, Message: message}
		case output == "":
			return domain.Report{Status: domain.ReportIncomplete, Message: shared.Limit(reviewer+" failed without output: "+runErr.Error(), maximumMessageBytes)}
		}
		finding := domain.Finding{Author: reviewer, Body: shared.Limit(output, maximumBodyBytes)}
		return domain.Report{Status: domain.ReportCompleted, Message: reviewer + " reported issues.", Items: []domain.Finding{finding}}
	}
}

type sarifLog struct {
	Runs []struct {
		Results []struct {
			RuleID  string `json:"ruleId"`
			Level   string `json:"level"`
			Message struct {
				Text string `json:"text"`
			} `json:"message"`
			Locations []struct {
				PhysicalLocation struct {
					ArtifactLocation struct {
						URI string `json:"uri"`
					} `json:"artifactLocation"`
					Region struct {
						StartLine int `json:"startLine"`
					} `json:"region"`
				} `json:"physicalLocation"`
			} `json:"locations"`
		} `json:"results"`
	} `json:"runs"`
}

func sarifPath(location string) string {
	if parsed, err := url.Parse(location); err == nil && parsed.Scheme == fileScheme {
		location = parsed.Path
	}
	return shared.Limit(strings.TrimPrefix(location, "./"), maximumPathBytes)
}

func sarifFormat(reviewer string) func(string, error) domain.Report {
	return func(output string, runErr error) domain.Report {
		var log sarifLog
		if json.Unmarshal([]byte(output), &log) != nil || log.Runs == nil {
			message := reviewer + " did not print a SARIF log."
			if runErr != nil {
				message += " " + runErr.Error()
			}
			return domain.Report{Status: domain.ReportIncomplete, Message: shared.Limit(message, maximumMessageBytes)}
		}
		report := domain.Report{Status: domain.ReportCompleted, Message: noFindingsMessage}
		total := 0
		for _, run := range log.Runs {
			for _, result := range run.Results {
				total++
				if len(report.Items) >= maximumFindingsLength {
					continue
				}
				finding := domain.Finding{Author: reviewer, Severity: shared.Limit(result.Level, maximumSeverityBytes), Body: shared.Limit(strings.TrimSpace(result.RuleID+"\n"+result.Message.Text), maximumBodyBytes)}
				if len(result.Locations) > 0 {
					place := result.Locations[0].PhysicalLocation
					finding.Path = sarifPath(place.ArtifactLocation.URI)
					finding.Line = max(0, place.Region.StartLine)
				}
				report.Items = append(report.Items, finding)
			}
		}
		switch {
		case total > len(report.Items):
			report.Message = "Showing the first 60 findings."
		case total > 0:
			report.Message = ""
		}
		return report
	}
}
