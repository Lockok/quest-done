package task

import "time"

type ScheduleType string

const (
	ScheduleDaily   ScheduleType = "daily"
	ScheduleMonthly ScheduleType = "monthly"
	ScheduleDates   ScheduleType = "dates"
	ScheduleEvenOdd ScheduleType = "even_odd"
)

type EvenOdd string

const (
	EvenOddEven EvenOdd = "even"
	EvenOddOdd  EvenOdd = "odd"
)

type Schedule struct {
	Type        ScheduleType `json:"type"`
	EveryNDays  *int         `json:"every_n_days,omitempty"`
	DaysOfMonth []int        `json:"days_of_month,omitempty"`
	Dates       []time.Time  `json:"dates,omitempty"`
	EvenOdd     *EvenOdd     `json:"even_odd,omitempty"`
}

func (t ScheduleType) Valid() bool {
	switch t {
	case ScheduleDaily, ScheduleMonthly, ScheduleDates, ScheduleEvenOdd:
		return true
	default:
		return false
	}
}

func (v EvenOdd) Valid() bool {
	switch v {
	case EvenOddEven, EvenOddOdd:
		return true
	default:
		return false
	}
}
