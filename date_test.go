package configreader_test

import (
	"errors"
	"testing"
	"time"

	configreader "github.com/ianflanagan1/config-reader"
)

func TestADateIsMadeFromItsParts(t *testing.T) {
	got, err := configreader.DateFromParts(2024, time.February, 29)
	if err != nil {
		t.Fatalf("DateFromParts() error = %v", err)
	}
	if got.Year != 2024 || got.Month != time.February || got.Day != 29 {
		t.Fatalf("DateFromParts() = %+v, want 2024-02-29", got)
	}
}

func TestDatesFromTheSamePartsAreEqual(t *testing.T) {
	first, err := configreader.DateFromParts(2026, time.December, 25)
	if err != nil {
		t.Fatalf("DateFromParts() error = %v", err)
	}
	second, err := configreader.DateFromParts(2026, time.December, 25)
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
			_, err := configreader.DateFromParts(tt.year, tt.month, tt.day)
			if !errors.Is(err, configreader.ErrInvalidDate) {
				t.Fatalf("DateFromParts() error = %v, want errors.Is(_, ErrInvalidDate)", err)
			}
		})
	}
}
