package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Schedule    *scheduleDTO      `json:"schedule"`
}

type taskDTO struct {
	ID          int64             `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Schedule    *scheduleDTO      `json:"schedule,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

type scheduleDTO struct {
	Type        taskdomain.ScheduleType `json:"type"`
	EveryNDays  *int                    `json:"every_n_days,omitempty"`
	DaysOfMonth []int                   `json:"days_of_month,omitempty"`
	Dates       []string                `json:"dates,omitempty"`
	EvenOdd     *taskdomain.EvenOdd     `json:"even_odd,omitempty"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		Schedule:    newScheduleDTO(task.Schedule),
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}
}

func newScheduleDTO(schedule *taskdomain.Schedule) *scheduleDTO {
	if schedule == nil {
		return nil
	}

	dto := &scheduleDTO{
		Type:        schedule.Type,
		EveryNDays:  schedule.EveryNDays,
		DaysOfMonth: schedule.DaysOfMonth,
		EvenOdd:     schedule.EvenOdd,
	}
	for _, value := range schedule.Dates {
		dto.Dates = append(dto.Dates, value.Format(time.DateOnly))
	}

	return dto
}
