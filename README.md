# config-reader

A small Go module for locating and loading an application's local TOML
configuration file.

The module deliberately does **not** own application configuration schemas,
default values, or business validation. Each importing application supplies a
parse function that turns the decoded TOML into its own config type, checking
it as it goes.

## Requirements

- Go 1.21 or later

## Install

```sh
go get github.com/ianflanagan1/config-reader
```

## Usage

Define the parser in the importing application. It receives the decoded TOML
as `configreader.Data` (a `map[string]any`) and returns the app's config or an
error:

```go
package appconfig

import (
    "errors"

    configreader "github.com/ianflanagan1/config-reader"
)

type Config struct {
    Host string
}

func Parse(data configreader.Data) (Config, error) {
    host, ok := data["host"].(string)
    if !ok || host == "" {
        return Config{}, errors.New("host must be a non-empty string")
    }
    return Config{Host: host}, nil
}
```

Load once during startup. Pass the path the user gave, or `nil` when they gave
none, to use the default files:

```go
var configFlag string
flagSet.StringVar(&configFlag, "config", "", "Path to the TOML config file")
if err := flagSet.Parse(arguments); err != nil {
    return err
}

var configPath *string // nil unless --config was passed
flagSet.Visit(func(f *flag.Flag) {
    if f.Name == "config" {
        configPath = &configFlag
    }
})

cfg, err := configreader.Load("myapp", configPath, appconfig.Parse)
if err != nil {
    return err
}

// Pass cfg or its values into the application's runtime components.
```

## File discovery

When the path passed to `Load` is non-nil, `Load` reads that file and skips
default discovery. An empty path is an error, and so is a file that can't be
read: neither falls back to the defaults.

When the path is `nil`, discovery is relative to the process's current working
directory and checks these two locations:

1. `./{appName}.toml`
2. `./.config/{appName}.toml`

Exactly one must exist. If neither exists, `Load` returns an error that matches
`configreader.ErrNoConfigFile`. If both exist, it returns an error that matches
`configreader.ErrMultipleConfigFiles`. Existing candidates must be regular
files; symbolic links to regular files are accepted.

`appName` must be a single filename component, without a path separator. Do
not include the `.toml` extension; otherwise `Load` returns an error that
matches `configreader.ErrInvalidAppName`.

## Decoding and validation

`Load` reads and decodes the file once and hands the result to the parse
function. Every key in the file reaches the parser, and `Load` itself doesn't
reject unknown keys, so a parser that only reads the keys it knows ignores
misspellings and stale keys. The application remains responsible for required
values, ranges, valid combinations, and application-specific defaults. A key
missing from the file is simply absent from `Data`.

## Example importer

The `examples/basic-importer` directory is a small importing CLI application.
It defines its own config schema, exposes a `--config` flag, uses default file
discovery when the flag is omitted, loads the TOML once, and validates the
result.

Run it from its own directory so the sample `example-cli.toml` is in the
process's current working directory:

```sh
cd examples/basic-importer
go run .
```

Use an explicit file:

```sh
go run . --config ./path/to/another.toml
```

To exercise the `.config` default, move the sample file to
`.config/example-cli.toml` (and remove the root-level copy first).

## Tests

From the module root:

```sh
go test ./...
```
