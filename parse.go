// Package tomlconfig turns the text of a TOML config file into an
// application's own config type.
//
// Applications define their own parsing rules as a ParseFunc. This package
// decodes the TOML, hands the decoded data to the ParseFunc and rejects any key
// the ParseFunc never read or can do without, so every key is required. It does no I/O: the application reads the file,
// or github.com/ianflanagan1/appconfig finds and reads it.
package tomlconfig

import (
	"fmt"
	"strings"
)

// ParseFunc turns a decoded TOML document into an application's config. It
// returns an error for any missing or invalid value, and does no I/O.
//
// Parse calls it several times to find the keys it never reads or can do
// without, so it must return the same for the same Data and change nothing
// outside itself. It must also return an error whenever an accessor does: it has
// no default for a missing key, and a key whose errors it drops is rejected as
// unknown.
type ParseFunc[T any] func(Data) (T, error)

// Parse decodes text as TOML and returns what parse makes of it. It returns
// parse's error unchanged, an error matching ErrUnknownKey that names each key
// in text that parse never read, and one matching ErrOptionalKey that names each
// key parse reads but can do without.
//
// A key is read if parse fails once the key's value is withheld, and required if
// parse fails once the key is left out. So after parse succeeds, Parse calls it
// again for each key of the document and of every table it reads. It can't see an
// optional key that text leaves out.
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

	refused := refusedKeys(data.values, func(values map[string]any) bool {
		_, err := parse(Data{path: "", values: values})
		return err != nil
	})
	if len(refused.unread) > 0 {
		return zero, fmt.Errorf("%s: %w", strings.Join(refused.unread, ", "), ErrUnknownKey)
	}
	if len(refused.optional) > 0 {
		return zero, fmt.Errorf("%s: %w: the parser must require every key it reads", strings.Join(refused.optional, ", "), ErrOptionalKey)
	}

	return result, nil
}
