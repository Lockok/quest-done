package task

import (
	"context"
	"testing"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type fakeRepository struct {
	tasks []taskdomain.Task
}

func (f fakeRepository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	return task, nil
}

func (f fakeRepository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	return nil, taskdomain.ErrNotFound
}

func (f fakeRepository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	return task, nil
}

func (f fakeRepository) Delete(ctx context.Context, id int64) error {
	return nil
}

func (f fakeRepository) List(ctx context.Context) ([]taskdomain.Task, error) {
	return f.tasks, nil
}

func TestListActiveFiltersTasksBySchedule(t *testing.T) {
	everyTwoDays := 2
	even := taskdomain.EvenOddEven
	odd := taskdomain.EvenOddOdd
	tasks := []taskdomain.Task{
		{
			ID:        1,
			Title:     "unscheduled",
			CreatedAt: mustDate(t, "2026-04-01"),
		},
		{
			ID:        2,
			Title:     "daily active",
			CreatedAt: mustDate(t, "2026-04-10"),
			Schedule: &taskdomain.Schedule{
				Type:       taskdomain.ScheduleDaily,
				EveryNDays: &everyTwoDays,
			},
		},
		{
			ID:        3,
			Title:     "even day active",
			CreatedAt: mustDate(t, "2026-04-01"),
			Schedule: &taskdomain.Schedule{
				Type:    taskdomain.ScheduleEvenOdd,
				EvenOdd: &even,
			},
		},
		{
			ID:        4,
			Title:     "odd day inactive",
			CreatedAt: mustDate(t, "2026-04-01"),
			Schedule: &taskdomain.Schedule{
				Type:    taskdomain.ScheduleEvenOdd,
				EvenOdd: &odd,
			},
		},
	}

	service := NewService(fakeRepository{tasks: tasks})
	active, err := service.ListActive(context.Background(), mustDate(t, "2026-04-14"))
	if err != nil {
		t.Fatalf("ListActive() error = %v", err)
	}

	if len(active) != 2 {
		t.Fatalf("ListActive() len = %d, want 2", len(active))
	}

	gotIDs := []int64{active[0].ID, active[1].ID}
	wantIDs := []int64{2, 3}
	for i := range wantIDs {
		if gotIDs[i] != wantIDs[i] {
			t.Fatalf("ListActive() ids = %v, want %v", gotIDs, wantIDs)
		}
	}
}

func TestListReturnsAllTasks(t *testing.T) {
	tasks := []taskdomain.Task{{ID: 1}, {ID: 2}}

	service := NewService(fakeRepository{tasks: tasks})
	got, err := service.List(context.Background())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(got) != len(tasks) {
		t.Fatalf("List() len = %d, want %d", len(got), len(tasks))
	}
}
