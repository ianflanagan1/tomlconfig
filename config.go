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

type Data map[string]any

func Load[T any](path string, parse func(Data) (T, error)) (T, error) {
	var result T

	file, err := os.Open(path)
	if err != nil {
		return result, fmt.Errorf("open TOML config file %q: %w", path, err)
	}
	defer file.Close()

	var data Data

	decoder := toml.NewDecoder(file)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&data); err != nil {
		return result, fmt.Errorf("decode TOML config file %q: %w", path, err)
	}

	result, err = parse(data)
	if err != nil {
		return result, fmt.Errorf("parse TOML config file %q: %w", path, err)
	}

	return result, nil
}