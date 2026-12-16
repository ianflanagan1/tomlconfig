package tomlconfig_test

import (
	"errors"
	"testing"
	"time"

	"github.com/ianflanagan1/tomlconfig"
)

func TestADateIsMadeFromItsParts(t *testing.T) {
	got, err := tomlconfig.DateFromParts(2024, time.February, 29)
	if err != nil {
		t.Fatalf("DateFromParts() error = %v", err)
	}
	if got.Year != 2024 || got.Month != time.February || got.Day != 29 {
		t.Fatalf("DateFromParts() = %+v, want 2024-02-29", got)
	}
}

func TestAMonthEndsOnItsLastDay(t *testing.T) {
	tests := []struct {
		name    string
		year    int
		month   time.Month
		lastDay int
	}{
		{name: "January has 31 days", year: 2026, month: time.January, lastDay: 31},
		{name: "February has 28 days in a common year", year: 2023, month: time.February, lastDay: 28},
		{name: "February has 29 days in a year divisible by 4", year: 2024, month: time.February, lastDay: 29},
		{name: "February has 28 days in a century not divisible by 400", year: 1900, month: time.February, lastDay: 28},
		{name: "February has 29 days in a century divisible by 400", year: 2000, month: time.February, lastDay: 29},
		{name: "February has 29 days in year 0", year: 0, month: time.February, lastDay: 29},
		{name: "March has 31 days", year: 2026, month: time.March, lastDay: 31},
		{name: "April has 30 days", year: 2026, month: time.April, lastDay: 30},
		{name: "May has 31 days", year: 2026, month: time.May, lastDay: 31},
		{name: "June has 30 days", year: 2026, month: time.June, lastDay: 30},
		{name: "July has 31 days", year: 2026, month: time.July, lastDay: 31},
		{name: "August has 31 days", year: 2026, month: time.August, lastDay: 31},
		{name: "September has 30 days", year: 2026, month: time.September, lastDay: 30},
		{name: "October has 31 days", year: 2026, month: time.October, lastDay: 31},
		{name: "November has 30 days", year: 2026, month: time.November, lastDay: 30},
		{name: "December has 31 days", year: 2026, month: time.December, lastDay: 31},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tomlconfig.DateFromParts(tt.year, tt.month, tt.lastDay)
			if err != nil {
				t.Fatalf("DateFromParts() on the last day: error = %v", err)
			}
			if got.Year != tt.year || got.Month != tt.month || got.Day != tt.lastDay {
				t.Fatalf("DateFromParts() = %+v, want %04d-%02d-%02d", got, tt.year, int(tt.month), tt.lastDay)
			}

			_, err = tomlconfig.DateFromParts(tt.year, tt.month, tt.lastDay+1)
			if !errors.Is(err, tomlconfig.ErrInvalidDate) {
				t.Fatalf("DateFromParts() on the day after: error = %v, want errors.Is(_, ErrInvalidDate)", err)
			}
		})
	}
}

func TestDatesFromTheSamePartsAreEqual(t *testing.T) {
	first, err := tomlconfig.DateFromParts(2026, time.December, 25)
	if err != nil {
		t.Fatalf("DateFromParts() error = %v", err)
	}
	second, err := tomlconfig.DateFromParts(2026, time.December, 25)
	if err != nil {
		t.Fatalf("DateFromParts() error = %v", err)
	}
	if first != second {
		t.Fatalf("%+v != %+v, want equal", first, second)
	}
}

func TestPartsThatNameNoCalendarDateAreErrInvalidDate(t *testing.T) {
	tests := []struct {
		name  string
		year  int
		month time.Month
		day   int
	}{
		{name: "the 29th of February in a common year", year: 2026, month: time.February, day: 29},
		{name: "the 31st of a 30-day month", year: 2026, month: time.April, day: 31},
		{name: "day zero", year: 2026, month: time.January, day: 0},
		{name: "month zero", year: 2026, month: 0, day: 1},
		{name: "month thirteen", year: 2026, month: 13, day: 1},
		{name: "a year before 0000", year: -1, month: time.January, day: 1},
		{name: "a year after 9999", year: 10000, month: time.January, day: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tomlconfig.DateFromParts(tt.year, tt.month, tt.day)
			if !errors.Is(err, tomlconfig.ErrInvalidDate) {
				t.Fatalf("DateFromParts() error = %v, want errors.Is(_, ErrInvalidDate)", err)
			}
		})
	}
}
