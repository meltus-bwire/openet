package service

import (
	projectapi "github.com/meltus-bwire/openet/internal/project/api"
)

func summaries(project *projectapi.Project) []projectapi.ProjectSummary {
	var rows []projectapi.ProjectSummary
	for _, otherProject := range project.All() {
		row := projectapi.ProjectSummary{ID: otherProject.Slug, Name: otherProject.ProjectName(), Team: len(otherProject.Agents), Running: len(otherProject.Active)}
		if agent := otherProject.Lead(); agent != nil {
			row.Lead = agent.Name
		}
		for _, task := range otherProject.Tasks {
			if task.State == projectapi.StateReview {
				row.Review++
			} else if task.State == projectapi.StateRunning && task.Sample {
				row.Running++
			}
		}
		for _, message := range otherProject.Messages {
			if len(message.Plan) > 0 && message.Decision == "" {
				row.Plans++
			}
		}
		rows = append(rows, row)
	}
	return rows
}
