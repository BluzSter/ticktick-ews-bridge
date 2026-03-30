package sync_test

import (
	"testing"
	"time"

	ticktickadapter "github.com/lmboltenkov/ticktick-ews-bridge/internal/adapters/ticktick"
)

func TestMapProjectDataTasksReturnsOnlyScheduledTasks(t *testing.T) {
	t.Parallel()

	projectData := ticktickadapter.ProjectDataResponse{
		Project: ticktickadapter.ProjectResponse{
			ID: "project-1",
		},
		Tasks: []ticktickadapter.TaskResponse{
			{
				ID:        "task-scheduled",
				ProjectID: "project-1",
				Title:     "Prepare roadmap",
				Content:   "Draft Q2 milestones",
				StartDate: "2026-03-31T09:00:00+03:00",
				DueDate:   "2026-03-31T10:00:00+03:00",
				TimeZone:  "Europe/Moscow",
			},
			{
				ID:        "task-unscheduled",
				ProjectID: "project-1",
				Title:     "Inbox idea",
				Content:   "No calendar date",
				TimeZone:  "Europe/Moscow",
			},
		},
	}

	tasks, err := ticktickadapter.MapProjectDataTasks(projectData)
	if err != nil {
		t.Fatalf("expected mapping to succeed, got %v", err)
	}

	if len(tasks) != 1 {
		t.Fatalf("expected one scheduled task, got %d", len(tasks))
	}

	task := tasks[0]
	if task.ID != "task-scheduled" {
		t.Fatalf("expected task id to be task-scheduled, got %q", task.ID)
	}

	if task.Description != "Draft Q2 milestones" {
		t.Fatalf("expected description to come from content, got %q", task.Description)
	}

	if task.TimeZone != "Europe/Moscow" {
		t.Fatalf("expected timezone to be preserved, got %q", task.TimeZone)
	}

	expectedStart := time.Date(2026, 3, 31, 9, 0, 0, 0, time.FixedZone("MSK", 3*60*60))
	if !task.StartAt.Equal(expectedStart) {
		t.Fatalf("expected start time %s, got %s", expectedStart, task.StartAt)
	}

	expectedDue := time.Date(2026, 3, 31, 10, 0, 0, 0, time.FixedZone("MSK", 3*60*60))
	if !task.DueAt.Equal(expectedDue) {
		t.Fatalf("expected due time %s, got %s", expectedDue, task.DueAt)
	}
}

func TestMapProjectDataTasksRejectsInvalidTime(t *testing.T) {
	t.Parallel()

	projectData := ticktickadapter.ProjectDataResponse{
		Project: ticktickadapter.ProjectResponse{
			ID: "project-1",
		},
		Tasks: []ticktickadapter.TaskResponse{
			{
				ID:        "task-invalid",
				ProjectID: "project-1",
				Title:     "Broken time",
				StartDate: "not-a-date",
			},
		},
	}

	_, err := ticktickadapter.MapProjectDataTasks(projectData)
	if err == nil {
		t.Fatal("expected invalid time mapping to fail")
	}
}

func TestMapProjectDataTasksAcceptsTickTickOffsetWithoutColon(t *testing.T) {
	t.Parallel()

	projectData := ticktickadapter.ProjectDataResponse{
		Project: ticktickadapter.ProjectResponse{
			ID: "project-1",
		},
		Tasks: []ticktickadapter.TaskResponse{
			{
				ID:        "task-offset-no-colon",
				ProjectID: "project-1",
				Title:     "Calendar task",
				StartDate: "2026-03-31T12:00:00.000+0000",
				DueDate:   "2026-03-31T13:30:00.000+0000",
			},
		},
	}

	tasks, err := ticktickadapter.MapProjectDataTasks(projectData)
	if err != nil {
		t.Fatalf("expected TickTick offset format to parse, got %v", err)
	}

	if len(tasks) != 1 {
		t.Fatalf("expected one task, got %d", len(tasks))
	}

	expectedStart := time.Date(2026, 3, 31, 12, 0, 0, 0, time.UTC)
	if !tasks[0].StartAt.Equal(expectedStart) {
		t.Fatalf("expected start time %s, got %s", expectedStart, tasks[0].StartAt)
	}

	expectedDue := time.Date(2026, 3, 31, 13, 30, 0, 0, time.UTC)
	if !tasks[0].DueAt.Equal(expectedDue) {
		t.Fatalf("expected due time %s, got %s", expectedDue, tasks[0].DueAt)
	}
}
