package task

import (
	"fmt"
	"sort"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

func IsTaskActiveOnDate(task taskdomain.Task, date time.Time) (bool, error) {
	if task.Schedule == nil {
		return false, nil
	}

	schedule, err := NormalizeSchedule(task.Schedule)
	if err != nil {
		return false, err
	}

	activeDate := dateOnly(date.UTC())
	startDate := dateOnly(task.CreatedAt.UTC())
	if task.CreatedAt.IsZero() {
		startDate = activeDate
	}
	if activeDate.Before(startDate) {
		return false, nil
	}

	switch schedule.Type {
	case taskdomain.ScheduleDaily:
		days := int(activeDate.Sub(startDate).Hours() / 24)
		return days%*schedule.EveryNDays == 0, nil
	case taskdomain.ScheduleMonthly:
		return containsInt(schedule.DaysOfMonth, activeDate.Day()), nil
	case taskdomain.ScheduleDates:
		return containsDate(schedule.Dates, activeDate), nil
	case taskdomain.ScheduleEvenOdd:
		if *schedule.EvenOdd == taskdomain.EvenOddEven {
			return activeDate.Day()%2 == 0, nil
		}
		return activeDate.Day()%2 != 0, nil
	default:
		return false, fmt.Errorf("%w: invalid schedule type", ErrInvalidInput)
	}
}

func NormalizeSchedule(schedule *taskdomain.Schedule) (*taskdomain.Schedule, error) {
	if schedule == nil {
		return nil, nil
	}
	if !schedule.Type.Valid() {
		return nil, fmt.Errorf("%w: invalid schedule type", ErrInvalidInput)
	}

	normalized := &taskdomain.Schedule{
		Type: schedule.Type,
	}

	switch schedule.Type {
	case taskdomain.ScheduleDaily:
		if schedule.EveryNDays == nil {
			return nil, fmt.Errorf("%w: every_n_days is required for daily schedule", ErrInvalidInput)
		}
		if *schedule.EveryNDays < 1 {
			return nil, fmt.Errorf("%w: every_n_days must be positive", ErrInvalidInput)
		}
		everyNDays := *schedule.EveryNDays
		normalized.EveryNDays = &everyNDays
	case taskdomain.ScheduleMonthly:
		if len(schedule.DaysOfMonth) == 0 {
			return nil, fmt.Errorf("%w: days_of_month is required for monthly schedule", ErrInvalidInput)
		}
		days, err := normalizeDaysOfMonth(schedule.DaysOfMonth)
		if err != nil {
			return nil, err
		}
		normalized.DaysOfMonth = days
	case taskdomain.ScheduleDates:
		if len(schedule.Dates) == 0 {
			return nil, fmt.Errorf("%w: dates is required for dates schedule", ErrInvalidInput)
		}
		normalized.Dates = normalizeDates(schedule.Dates)
	case taskdomain.ScheduleEvenOdd:
		if schedule.EvenOdd == nil || !schedule.EvenOdd.Valid() {
			return nil, fmt.Errorf("%w: even_odd must be even or odd", ErrInvalidInput)
		}
		evenOdd := *schedule.EvenOdd
		normalized.EvenOdd = &evenOdd
	}

	return normalized, nil
}

func normalizeDaysOfMonth(days []int) ([]int, error) {
	seen := make(map[int]struct{}, len(days))
	result := make([]int, 0, len(days))
	for _, day := range days {
		if day < 1 || day > 30 {
			return nil, fmt.Errorf("%w: day of month must be between 1 and 30", ErrInvalidInput)
		}
		if _, ok := seen[day]; ok {
			continue
		}
		seen[day] = struct{}{}
		result = append(result, day)
	}
	sort.Ints(result)
	return result, nil
}

func normalizeDates(dates []time.Time) []time.Time {
	seen := make(map[string]struct{}, len(dates))
	result := make([]time.Time, 0, len(dates))
	for _, value := range dates {
		date := dateOnly(value.UTC())
		key := date.Format(time.DateOnly)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, date)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Before(result[j])
	})
	return result
}

func containsInt(values []int, needle int) bool {
	for _, value := range values {
		if value == needle {
			return true
		}
	}
	return false
}

func containsDate(values []time.Time, needle time.Time) bool {
	for _, value := range values {
		if dateOnly(value.UTC()).Equal(needle) {
			return true
		}
	}
	return false
}

func dateOnly(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}
