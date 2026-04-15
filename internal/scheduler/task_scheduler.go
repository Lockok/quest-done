package scheduler

import (
	"context"
	"log/slog"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	taskusecase "example.com/taskservice/internal/usecase/task"
)

type TaskLister interface {
	List(ctx context.Context) ([]taskdomain.Task, error)
}

type TaskScheduler struct {
	tasks    TaskLister
	interval time.Duration
	logger   *slog.Logger
	now      func() time.Time
}

func NewTaskScheduler(tasks TaskLister, interval time.Duration, logger *slog.Logger) *TaskScheduler {
	if interval <= 0 {
		interval = time.Hour
	}

	return &TaskScheduler{
		tasks:    tasks,
		interval: interval,
		logger:   logger,
		now:      func() time.Time { return time.Now().UTC() },
	}
}

func (s *TaskScheduler) Run(ctx context.Context) {
	s.logActiveTasks(ctx)

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.logActiveTasks(ctx)
		}
	}
}

func (s *TaskScheduler) ActiveTasks(ctx context.Context, at time.Time) ([]taskdomain.Task, error) {
	tasks, err := s.tasks.List(ctx)
	if err != nil {
		return nil, err
	}

	active := make([]taskdomain.Task, 0)
	for i := range tasks {
		if tasks[i].Schedule == nil {
			continue
		}

		ok, err := taskusecase.IsTaskActiveOnDate(tasks[i], at)
		if err != nil {
			return nil, err
		}
		if ok {
			active = append(active, tasks[i])
		}
	}

	return active, nil
}

func (s *TaskScheduler) logActiveTasks(ctx context.Context) {
	active, err := s.ActiveTasks(ctx, s.now())
	if err != nil {
		s.logger.Error("check active scheduled tasks", "error", err)
		return
	}

	s.logger.Info("active scheduled tasks", "count", len(active))
}
