// Package tomlconfig turns the text of a TOML config file into an
// application's own config type.
//
// Applications define their own parsing rules as a ParseFunc. This package
// decodes the TOML, hands the decoded data to the ParseFunc and rejects any key
// the ParseFunc never read. It does no I/O: the application reads the file,
// or github.com/ianflanagan1/appconfig finds and reads it.
package tomlconfig

import (
	"fmt"
	"strings"
)

// ParseFunc turns a decoded TOML document into an application's config. It
// returns an error for any missing or invalid value, and does no I/O.
//
// Parse calls it several times to find the keys it never reads, so it must
// return the same for the same Data and change nothing outside itself. It must
// also return an error whenever an accessor does, except for an ErrMissingKey
// it has a default for: a key whose other errors it drops is rejected as
// unknown.
type ParseFunc[T any] func(Data) (T, error)

// Parse decodes text as TOML and returns what parse makes of it. It returns
// parse's error unchanged, and an error matching ErrUnknownKey that names each
// key in text that parse never read.
//
// A key is read if parse fails once the key's value is withheld. So after parse
// succeeds, Parse calls it again for each key of the document and of every
// table it reads.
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

	unread := unreadKeys(data.values, func(values map[string]any) bool {
		_, err := parse(Data{path: "", values: values})
		return err != nil
	})
	if len(unread) > 0 {
		return zero, fmt.Errorf("%s: %w", strings.Join(unread, ", "), ErrUnknownKey)
	}

	return result, nil
}
