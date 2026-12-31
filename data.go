package tomlconfig

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/pelletier/go-toml/v2"
)

// sentinelError is the type of the errors this package's callers test for.
// Its errors are constants, so no code can assign one, and match by their
// text, so each has a text of its own.
type sentinelError string

// Error returns the error's text.
func (e sentinelError) Error() string { return string(e) }

const (
	// ErrMissingKey is returned by a Data accessor when the key is absent.
	ErrMissingKey = sentinelError("missing key")

	// ErrWrongType is returned by a Data accessor when the key's value, or an
	// element of it, is not of the type asked for.
	ErrWrongType = sentinelError("wrong type")

	// ErrUnknownKey is returned by Parse when the file has keys its ParseFunc
	// never read.
	ErrUnknownKey = sentinelError("unknown key")

	// ErrOptionalKey is matched by the error Parse returns for a key that the
	// ParseFunc reads but can do without.
	ErrOptionalKey = sentinelError("optional key")
)

// Data is a decoded TOML document, or one of its tables, as handed to an
// application's ParseFunc. Read its values with its accessors, whose errors name
// the key's full path, such as "server.port" or "servers[1].host".
//
// Reading a Data changes nothing, so it is safe for concurrent use.
type Data struct {
	path   string
	values map[string]any
}

// DataFromTOML decodes a TOML document. Parse calls it on a config file's
// contents; an application's tests can call it to build input for its ParseFunc.
func DataFromTOML(text string) (Data, error) {
	var values map[string]any
	if err := toml.Unmarshal([]byte(text), &values); err != nil {
		return Data{}, err
	}
	return Data{path: "", values: values}, nil
}

// String returns the string at key.
func (d Data) String(key string) (string, error) {
	value, err := scalar(d, key, "string", asString)
	if err != nil {
		return "", err
	}
	return value, nil
}

// Int returns the integer at key. A float, even a whole one, is ErrWrongType,
// and so is an integer outside the range of int.
func (d Data) Int(key string) (int, error) {
	value, err := scalar(d, key, "integer", asInt)
	if err != nil {
		return 0, err
	}
	return value, nil
}

// Float returns the float at key. An integer is ErrWrongType, so write 1.0
// rather than 1, and so are nan and inf.
func (d Data) Float(key string) (float64, error) {
	value, err := scalar(d, key, "finite float", asFloat)
	if err != nil {
		return 0, err
	}
	return value, nil
}

// Bool returns the boolean at key.
func (d Data) Bool(key string) (bool, error) {
	value, err := scalar(d, key, "boolean", asBool)
	if err != nil {
		return false, err
	}
	return value, nil
}

// DateTime returns the offset date-time at key, such as
// 2026-12-02T09:30:00+01:00, as the instant it names, keeping its offset.
// TOML's local date-times, dates and times name no instant, so each is
// ErrWrongType.
func (d Data) DateTime(key string) (time.Time, error) {
	value, err := scalar(d, key, "offset date-time", asDateTime)
	if err != nil {
		return time.Time{}, err
	}
	return value, nil
}

// Date returns the local date at key, such as 2026-12-25. A date-time, local
// or offset, is ErrWrongType, even at midnight.
func (d Data) Date(key string) (Date, error) {
	value, err := scalar(d, key, "local date", asDate)
	if err != nil {
		return Date{}, err
	}
	return value, nil
}

// Table returns the table at key, whose accessors' errors name keys by their
// full path through it.
func (d Data) Table(key string) (Data, error) {
	values, err := scalar(d, key, "table", asTable)
	if err != nil {
		return Data{}, err
	}
	return Data{path: d.pathOf(key), values: values}, nil
}

// Strings returns the array of strings at key. An element of another type is
// ErrWrongType, named by its index, such as "names[1]".
func (d Data) Strings(key string) ([]string, error) {
	values, err := array(d, key, "string", asString)
	if err != nil {
		return nil, err
	}
	return values, nil
}

// Ints returns the array of integers at key, each read as Int reads one.
func (d Data) Ints(key string) ([]int, error) {
	values, err := array(d, key, "integer", asInt)
	if err != nil {
		return nil, err
	}
	return values, nil
}

// Floats returns the array of floats at key, each read as Float reads one.
func (d Data) Floats(key string) ([]float64, error) {
	values, err := array(d, key, "finite float", asFloat)
	if err != nil {
		return nil, err
	}
	return values, nil
}

// Bools returns the array of booleans at key.
func (d Data) Bools(key string) ([]bool, error) {
	values, err := array(d, key, "boolean", asBool)
	if err != nil {
		return nil, err
	}
	return values, nil
}

// DateTimes returns the array of offset date-times at key, each read as
// DateTime reads one.
func (d Data) DateTimes(key string) ([]time.Time, error) {
	values, err := array(d, key, "offset date-time", asDateTime)
	if err != nil {
		return nil, err
	}
	return values, nil
}

// Dates returns the array of local dates at key, each read as Date reads one.
func (d Data) Dates(key string) ([]Date, error) {
	values, err := array(d, key, "local date", asDate)
	if err != nil {
		return nil, err
	}
	return values, nil
}

// Tables returns the array of tables at key, such as TOML's [[servers]].
// Each table's accessors name keys by their index, such as "servers[1].host".
func (d Data) Tables(key string) ([]Data, error) {
	tables, err := array(d, key, "table", asTable)
	if err != nil {
		return nil, err
	}
	result := make([]Data, 0, len(tables))
	for i, values := range tables {
		result = append(result, Data{path: elementPath(d.pathOf(key), i), values: values})
	}
	return result, nil
}

// ParseKey reads key with read, such as Data.Int, and returns what parse makes
// of the value. An error from read is returned unchanged, since it already
// names the key, and parse isn't called. An error from parse is wrapped with
// the key's full path, such as "server.port: must be between 1 and 65535", so
// parse needn't know which key it was given.
func ParseKey[R any, T any](d Data, key string, read func(Data, string) (R, error), parse func(R) (T, error)) (T, error) {
	var zero T

	value, err := read(d, key)
	if err != nil {
		return zero, err
	}
	parsed, err := parse(value)
	if err != nil {
		return zero, fmt.Errorf("%s: %w", d.pathOf(key), err)
	}
	return parsed, nil
}

func scalar[T any](d Data, key string, want string, as func(any) (T, bool)) (T, error) {
	var zero T

	value, err := d.lookup(key)
	if err != nil {
		return zero, err
	}
	converted, ok := as(value)
	if !ok {
		return zero, wrongType(d.pathOf(key), want)
	}
	return converted, nil
}

func array[T any](d Data, key string, want string, as func(any) (T, bool)) ([]T, error) {
	value, err := d.lookup(key)
	if err != nil {
		return nil, err
	}
	elements, ok := value.([]any)
	if !ok {
		return nil, wrongType(d.pathOf(key), "array")
	}
	result := make([]T, 0, len(elements))
	for i, element := range elements {
		converted, ok := as(element)
		if !ok {
			return nil, wrongType(elementPath(d.pathOf(key), i), want)
		}
		result = append(result, converted)
	}
	return result, nil
}

func asString(value any) (string, bool) {
	s, ok := value.(string)
	if !ok {
		return "", false
	}
	return s, true
}

func asInt(value any) (int, bool) {
	i, ok := value.(int64)
	if !ok || i < math.MinInt || i > math.MaxInt {
		return 0, false
	}
	return int(i), true
}

func asFloat(value any) (float64, bool) {
	f, ok := value.(float64)
	if !ok || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

func asBool(value any) (bool, bool) {
	b, ok := value.(bool)
	if !ok {
		return false, false
	}
	return b, true
}

// asDateTime accepts only time.Time, which go-toml decodes offset date-times
// to; it decodes the local kinds to its own LocalDateTime, LocalDate and
// LocalTime types.
func asDateTime(value any) (time.Time, bool) {
	t, ok := value.(time.Time)
	if !ok {
		return time.Time{}, false
	}
	return t, true
}

// asDate accepts only go-toml's LocalDate, which it decodes local dates to.
// go-toml has already checked that the date exists, so DateFromParts can't
// fail here.
func asDate(value any) (Date, bool) {
	local, ok := value.(toml.LocalDate)
	if !ok {
		return Date{}, false
	}
	date, err := DateFromParts(local.Year, time.Month(local.Month), local.Day)
	if err != nil {
		panic(fmt.Sprintf("go-toml decoded an invalid date: %v", err))
	}
	return date, true
}

func asTable(value any) (map[string]any, bool) {
	values, ok := value.(map[string]any)
	if !ok {
		return nil, false
	}
	return values, true
}

func wrongType(path string, want string) error {
	return fmt.Errorf("%s: %w, want %s", path, ErrWrongType, want)
}

func elementPath(path string, index int) string {
	return path + "[" + strconv.Itoa(index) + "]"
}

func (d Data) lookup(key string) (any, error) {
	value, exists := d.values[key]
	if !exists {
		return nil, fmt.Errorf("%s: %w", d.pathOf(key), ErrMissingKey)
	}
	if _, isWithheld := value.(withheld); isWithheld {
		return nil, fmt.Errorf("%s: %w", d.pathOf(key), errWithheld)
	}
	return value, nil
}

func (d Data) pathOf(key string) string {
	return keyPath(d.path, key)
}

// keyPath returns the full path of key in the table at path, which is empty
// for the document itself.
func keyPath(path string, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}
