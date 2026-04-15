package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	schedule, err := marshalSchedule(task.Schedule)
	if err != nil {
		return nil, err
	}

	const query = `
		INSERT INTO tasks (title, description, status, schedule, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, title, description, status, schedule, created_at, updated_at
	`

	row := r.pool.QueryRow(ctx, query, task.Title, task.Description, task.Status, schedule, task.CreatedAt, task.UpdatedAt)
	return scanTask(row)
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, schedule, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)
	found, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}

	return found, nil
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	schedule, err := marshalSchedule(task.Schedule)
	if err != nil {
		return nil, err
	}

	const query = `
		UPDATE tasks
		SET title = $1,
			description = $2,
			status = $3,
			schedule = $4,
			updated_at = $5
		WHERE id = $6
		RETURNING id, title, description, status, schedule, created_at, updated_at
	`

	row := r.pool.QueryRow(ctx, query, task.Title, task.Description, task.Status, schedule, task.UpdatedAt, task.ID)
	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}

	return updated, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM tasks WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}

	return nil
}

func (r *Repository) List(ctx context.Context) ([]taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, schedule, created_at, updated_at
		FROM tasks
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task         taskdomain.Task
		status       string
		scheduleData []byte
	)

	if err := scanner.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&status,
		&scheduleData,
		&task.CreatedAt,
		&task.UpdatedAt,
	); err != nil {
		return nil, err
	}

	schedule, err := unmarshalSchedule(scheduleData)
	if err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)
	task.Schedule = schedule

	return &task, nil
}

type scheduleRecord struct {
	Type        taskdomain.ScheduleType `json:"type"`
	EveryNDays  *int                    `json:"every_n_days,omitempty"`
	DaysOfMonth []int                   `json:"days_of_month,omitempty"`
	Dates       []string                `json:"dates,omitempty"`
	EvenOdd     *taskdomain.EvenOdd     `json:"even_odd,omitempty"`
}

func marshalSchedule(schedule *taskdomain.Schedule) ([]byte, error) {
	if schedule == nil {
		return nil, nil
	}

	record := scheduleRecord{
		Type:        schedule.Type,
		EveryNDays:  schedule.EveryNDays,
		DaysOfMonth: schedule.DaysOfMonth,
		EvenOdd:     schedule.EvenOdd,
	}
	for _, value := range schedule.Dates {
		record.Dates = append(record.Dates, value.Format(time.DateOnly))
	}

	return json.Marshal(record)
}

func unmarshalSchedule(data []byte) (*taskdomain.Schedule, error) {
	if len(data) == 0 {
		return nil, nil
	}

	var record scheduleRecord
	if err := json.Unmarshal(data, &record); err != nil {
		return nil, err
	}

	schedule := &taskdomain.Schedule{
		Type:        record.Type,
		EveryNDays:  record.EveryNDays,
		DaysOfMonth: record.DaysOfMonth,
		EvenOdd:     record.EvenOdd,
	}

	for _, value := range record.Dates {
		parsed, err := time.Parse(time.DateOnly, value)
		if err != nil {
			return nil, err
		}
		schedule.Dates = append(schedule.Dates, parsed)
	}

	return schedule, nil
}
