package task

import (
	"time"
)

type RecurrenceType string

const (
	TypeDaily   RecurrenceType = "daily"
	TypeMonthly RecurrenceType = "monthly"
	TypeYearly  RecurrenceType = "yearly"
	TypeEven    RecurrenceType = "even"
	TypeOdd     RecurrenceType = "odd"
)

type RecurrenceRule struct {
	Type  RecurrenceType `json:"type"`
	Day   int            `json:"day,omitempty"`
	Month int            `json:"month,omitempty"`
}

type Template struct {
	ID              int64          `json:"id"`
	Title           string         `json:"title"`
	Description     string         `json:"description"`
	Rule            RecurrenceRule `json:"rule"`
	LastGeneratedAt time.Time      `json:"last_generated_at"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

func (r RecurrenceRule) Valid() bool {
	switch r.Type {
	case TypeDaily, TypeEven, TypeOdd:
		return true

	case TypeMonthly:
		return r.Day >= 1 && r.Day <= 31

	case TypeYearly:
		if r.Month < 1 || r.Month > 12 || r.Day < 1 || r.Day > 31 {
			return false
		}
		//это действие проверит, не ошибся ли пользователь с количесвтом дней в месяце (проверяестя високосный год)
		t := time.Date(2024, time.Month(r.Month), r.Day, 0, 0, 0, 0, time.UTC)
		return t.Month() == time.Month(r.Month)

	default:
		return false
	}
}
