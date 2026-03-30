package ticktick

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	domainsync "github.com/lmboltenkov/ticktick-ews-bridge/internal/domain/sync"
)

type PlannedTaskReader struct {
	client *Client
}

func NewPlannedTaskReader(client *Client) *PlannedTaskReader {
	return &PlannedTaskReader{client: client}
}

func (r *PlannedTaskReader) LoadPlannedTasks(ctx context.Context) ([]domainsync.PlannedTask, error) {
	projects, err := r.client.GetProjects(ctx)
	if err != nil {
		return nil, err
	}

	var tasks []domainsync.PlannedTask
	for _, project := range projects {
		projectData, err := r.client.GetProjectData(ctx, project.ID)
		if err != nil {
			return nil, err
		}

		mappedTasks, err := MapProjectDataTasks(projectData)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, mappedTasks...)
	}

	slices.SortFunc(tasks, func(left, right domainsync.PlannedTask) int {
		leftTime := firstScheduledTime(left)
		rightTime := firstScheduledTime(right)

		switch {
		case leftTime.Before(rightTime):
			return -1
		case leftTime.After(rightTime):
			return 1
		default:
			return strings.Compare(left.Title, right.Title)
		}
	})

	return tasks, nil
}

func MapProjectDataTasks(projectData ProjectDataResponse) ([]domainsync.PlannedTask, error) {
	var tasks []domainsync.PlannedTask

	for _, task := range projectData.Tasks {
		startAt, err := parseTickTickTime(task.StartDate)
		if err != nil {
			return nil, fmt.Errorf("map task %s start date: %w", task.ID, err)
		}

		dueAt, err := parseTickTickTime(task.DueDate)
		if err != nil {
			return nil, fmt.Errorf("map task %s due date: %w", task.ID, err)
		}

		mappedTask := domainsync.PlannedTask{
			ID:          task.ID,
			ProjectID:   firstNonEmpty(task.ProjectID, projectData.Project.ID),
			Title:       task.Title,
			Description: firstNonEmpty(task.Desc, task.Content),
			TimeZone:    task.TimeZone,
			StartAt:     startAt,
			DueAt:       dueAt,
		}

		if !mappedTask.IsScheduled() {
			continue
		}

		tasks = append(tasks, mappedTask)
	}

	return tasks, nil
}

func parseTickTickTime(value string) (time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return time.Time{}, nil
	}

	layouts := []string{
		time.RFC3339,
		"2006-01-02T15:04:05.000-0700",
		"2006-01-02T15:04:05-0700",
	}

	var lastErr error
	for _, layout := range layouts {
		parsed, err := time.Parse(layout, value)
		if err == nil {
			return parsed, nil
		}
		lastErr = err
	}

	return time.Time{}, lastErr
}

func firstScheduledTime(task domainsync.PlannedTask) time.Time {
	if !task.StartAt.IsZero() {
		return task.StartAt
	}

	return task.DueAt
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed != "" {
			return trimmed
		}
	}

	return ""
}
