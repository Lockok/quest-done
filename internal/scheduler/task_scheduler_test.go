package scheduler

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type fakeTaskLister struct {
	tasks []taskdomain.Task
	err   error
}

func (f fakeTaskLister) List(ctx context.Context) ([]taskdomain.Task, error) {
	return f.tasks, f.err
}

func TestActiveTasksUsesEmbeddedTaskSchedule(t *testing.T) {
	everyTwoDays := 2
	even := taskdomain.EvenOddEven
	tasks := []taskdomain.Task{
		{
			ID:        1,
			Title:     "unscheduled",
			CreatedAt: mustDate(t, "2026-04-01"),
		},
		{
			ID:        2,
			Title:     "daily active",
			CreatedAt: mustDate(t, "2026-04-01"),
			Schedule: &taskdomain.Schedule{
				Type:       taskdomain.ScheduleDaily,
				EveryNDays: &everyTwoDays,
			},
		},
		{
			ID:        3,
			Title:     "even day inactive",
			CreatedAt: mustDate(t, "2026-04-01"),
			Schedule: &taskdomain.Schedule{
				Type:    taskdomain.ScheduleEvenOdd,
				EvenOdd: &even,
			},
		},
	}

	scheduler := NewTaskScheduler(fakeTaskLister{tasks: tasks}, time.Hour, slog.New(slog.NewTextHandler(io.Discard, nil)))
	active, err := scheduler.ActiveTasks(context.Background(), mustDate(t, "2026-04-03"))
	if err != nil {
		t.Fatalf("ActiveTasks() error = %v", err)
	}

	if len(active) != 1 {
		t.Fatalf("ActiveTasks() len = %d, want 1", len(active))
	}
	if active[0].ID != 2 {
		t.Fatalf("ActiveTasks()[0].ID = %d, want 2", active[0].ID)
	}
}

func mustDate(t *testing.T, value string) time.Time {
	t.Helper()

	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil {
		t.Fatalf("parse date %q: %v", value, err)
	}
	return parsed
}
