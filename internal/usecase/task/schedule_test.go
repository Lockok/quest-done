package task

import (
	"testing"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

func TestIsTaskActiveOnDateDailyInterval(t *testing.T) {
	everyThreeDays := 3
	task := baseScheduledTask(taskdomain.Schedule{
		Type:       taskdomain.ScheduleDaily,
		EveryNDays: &everyThreeDays,
	})

	tests := []struct {
		name string
		at   string
		want bool
	}{
		{name: "creation date", at: "2026-04-01", want: true},
		{name: "before interval", at: "2026-04-02", want: false},
		{name: "next interval", at: "2026-04-04", want: true},
		{name: "leap year day keeps day distance", at: "2028-02-29", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := IsTaskActiveOnDate(task, mustDate(t, tt.at))
			if err != nil {
				t.Fatalf("IsTaskActiveOnDate() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("IsTaskActiveOnDate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsTaskActiveOnDateMonthly(t *testing.T) {
	task := baseScheduledTask(taskdomain.Schedule{
		Type:        taskdomain.ScheduleMonthly,
		DaysOfMonth: []int{15, 30},
	})

	got, err := IsTaskActiveOnDate(task, mustDate(t, "2026-04-15"))
	if err != nil {
		t.Fatalf("IsTaskActiveOnDate() error = %v", err)
	}
	if !got {
		t.Fatal("IsTaskActiveOnDate() = false, want true on the 15th")
	}

	got, err = IsTaskActiveOnDate(task, mustDate(t, "2026-04-16"))
	if err != nil {
		t.Fatalf("IsTaskActiveOnDate() error = %v", err)
	}
	if got {
		t.Fatal("IsTaskActiveOnDate() = true, want false for unlisted day")
	}
}

func TestIsTaskActiveOnDateSpecificDates(t *testing.T) {
	task := baseScheduledTask(taskdomain.Schedule{
		Type:  taskdomain.ScheduleDates,
		Dates: []time.Time{mustDate(t, "2026-04-11"), mustDate(t, "2026-05-01")},
	})

	got, err := IsTaskActiveOnDate(task, mustDate(t, "2026-04-11"))
	if err != nil {
		t.Fatalf("IsTaskActiveOnDate() error = %v", err)
	}
	if !got {
		t.Fatal("IsTaskActiveOnDate() = false, want true for listed date")
	}

	got, err = IsTaskActiveOnDate(task, mustDate(t, "2026-04-12"))
	if err != nil {
		t.Fatalf("IsTaskActiveOnDate() error = %v", err)
	}
	if got {
		t.Fatal("IsTaskActiveOnDate() = true, want false for unlisted date")
	}
}

func TestIsTaskActiveOnDateEvenOddDays(t *testing.T) {
	even := taskdomain.EvenOddEven
	evenTask := baseScheduledTask(taskdomain.Schedule{
		Type:    taskdomain.ScheduleEvenOdd,
		EvenOdd: &even,
	})

	got, err := IsTaskActiveOnDate(evenTask, mustDate(t, "2026-04-12"))
	if err != nil {
		t.Fatalf("IsTaskActiveOnDate() error = %v", err)
	}
	if !got {
		t.Fatal("even schedule should be active on day 12")
	}

	odd := taskdomain.EvenOddOdd
	oddTask := baseScheduledTask(taskdomain.Schedule{
		Type:    taskdomain.ScheduleEvenOdd,
		EvenOdd: &odd,
	})

	got, err = IsTaskActiveOnDate(oddTask, mustDate(t, "2026-04-13"))
	if err != nil {
		t.Fatalf("IsTaskActiveOnDate() error = %v", err)
	}
	if !got {
		t.Fatal("odd schedule should be active on day 13")
	}
}

func TestIsTaskActiveOnDateUnscheduledTask(t *testing.T) {
	got, err := IsTaskActiveOnDate(taskdomain.Task{}, mustDate(t, "2026-04-14"))
	if err != nil {
		t.Fatalf("IsTaskActiveOnDate() error = %v", err)
	}
	if got {
		t.Fatal("unscheduled task should not be active")
	}
}

func TestNormalizeScheduleValidation(t *testing.T) {
	_, err := NormalizeSchedule(&taskdomain.Schedule{Type: taskdomain.ScheduleMonthly, DaysOfMonth: []int{31}})
	if err == nil {
		t.Fatal("NormalizeSchedule() error = nil, want invalid day of month")
	}
}

func baseScheduledTask(schedule taskdomain.Schedule) taskdomain.Task {
	return taskdomain.Task{
		Title:     "test",
		Status:    taskdomain.StatusNew,
		Schedule:  &schedule,
		CreatedAt: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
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
