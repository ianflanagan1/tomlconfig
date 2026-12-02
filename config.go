// Package configreader locates and loads application-owned TOML configuration.
//
// Applications define their own parsing rules. This package handles file
// discovery, file I/O, TOML decoding, and supplying decoded data to the parser.
package configreader

import (
	"fmt"
	"os"

	"github.com/pelletier/go-toml/v2"
)

// Data is a decoded TOML document, as handed to an application's parser.
type Data map[string]any

// Load finds the application's TOML config file, decodes it and returns what
// parse makes of it.
//
// When path is non-nil, Load reads that file and skips default discovery. An
// empty string is an error, not a request for the defaults, and a file that
// can't be read is an error rather than a fallback to the defaults.
//
// When path is nil, Load looks relative to the process's current working
// directory for ./{appName}.toml and ./.config/{appName}.toml, and reads the
// one that exists. It returns ErrNoConfigFile if neither exists,
// ErrMultipleConfigFiles if both do, and ErrInvalidAppName if appName isn't a
// single filename component without an extension.
//
// Every error that concerns a file names it.
func Load[T any](appName string, path *string, parse func(Data) (T, error)) (T, error) {
	var result T

	resolved, err := resolvePath(appName, path)
	if err != nil {
		return result, err
	}

	file, err := os.Open(resolved)
	if err != nil {
		return result, fmt.Errorf("open TOML config file %q: %w", resolved, err)
	}
	defer file.Close()

	var data Data

	decoder := toml.NewDecoder(file)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&data); err != nil {
		return result, fmt.Errorf("decode TOML config file %q: %w", resolved, err)
	}

	result, err = parse(data)
	if err != nil {
		return result, fmt.Errorf("parse TOML config file %q: %w", resolved, err)
	}

	return result, nil
}
