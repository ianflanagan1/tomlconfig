package tomlconfig

import (
	"fmt"
	"time"
)

// ErrInvalidDate is returned by DateFromParts when its parts name no calendar
// date that TOML can write.
const ErrInvalidDate = sentinelError("invalid date")

// Date is a calendar date with no time of day or zone, as TOML writes
// 2026-12-25. Two Dates are equal under == when their parts are.
//
// Make one with DateFromParts, never as a literal, so that it names a real
// date.
type Date struct {
	Year  int
	Month time.Month
	Day   int
}

// DateFromParts returns the Date with the given parts. It returns
// ErrInvalidDate unless the year is from 0000 to 9999, as TOML allows, and the
// month and day name a date in that year.
func DateFromParts(year int, month time.Month, day int) (Date, error) {
	if year < 0 || year > 9999 ||
		month < time.January || month > time.December ||
		day < 1 || day > daysIn(year, month) {
		return Date{}, fmt.Errorf("%w: %04d-%02d-%02d", ErrInvalidDate, year, int(month), day)
	}
	return Date{Year: year, Month: month, Day: day}, nil
}

// daysIn returns the number of days in month. It works them out rather than
// asking time.Date, which can read the machine's local time zone.
func daysIn(year int, month time.Month) int {
	switch month {
	case time.February:
		if year%4 == 0 && (year%100 != 0 || year%400 == 0) {
			return 29
		}
		return 28
	case time.April, time.June, time.September, time.November:
		return 30
	default:
		return 31
	}
}
