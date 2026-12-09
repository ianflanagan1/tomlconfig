// Package tomlconfig turns the text of a TOML config file into an
// application's own config type.
//
// Applications define their own parsing rules as a ParseFunc. This package
// decodes the TOML, hands the decoded data to the ParseFunc and rejects any key
// the ParseFunc never read. It does no I/O: the application reads the file,
// or github.com/ianflanagan1/appconfig finds and reads it.
package tomlconfig

import "fmt"

// ParseFunc turns a decoded TOML document into an application's config. It
// returns an error for any missing or invalid value, and does no I/O.
type ParseFunc[T any] func(Data) (T, error)

// Parse decodes text as TOML and returns what parse makes of it. It returns
// parse's error unchanged, and an error matching ErrUnknownKey that names each
// key in text that parse never read.
func Parse[T any](text string, parse ParseFunc[T]) (T, error) {
	var zero T

	data, err := DataFromTOML(text)
	if err != nil {
		return zero, fmt.Errorf("decode TOML: %w", err)
	}

	result, err := parse(data)
	if err != nil {
		return zero, err
	}

	if err := data.checkAllRead(); err != nil {
		return zero, err
	}

	return result, nil
}
