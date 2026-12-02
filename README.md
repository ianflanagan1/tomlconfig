# config-reader

A small Go module for locating and loading an application's local TOML
configuration file.

The module deliberately does **not** own application configuration schemas,
default values, or business validation. Each importing application defines a
typed Go struct and validates the resulting value itself.

## Requirements

- Go 1.21 or later

## Install

```sh
go get github.com/ianflanagan1/config-reader
```

## Usage

Define the schema in the importing application:

```go
package appconfig

import "errors"

type Config struct {
    Database Database `toml:"database"`
}

type Database struct {
    Host string `toml:"host"`
    Port int    `toml:"port"`
}

func (c Config) Validate() error {
    if c.Database.Host == "" {
        return errors.New("database.host is required")
    }
    if c.Database.Port < 1 || c.Database.Port > 65535 {
        return errors.New("database.port must be between 1 and 65535")
    }
    return nil
}
```

Resolve the path and load once during startup:

```go
configPath := flag.String("config", "", "Path to the TOML config file")
flag.Parse()

path, err := configreader.ResolvePath("myapp", *configPath)
if err != nil {
    return err
}

cfg, err := configreader.Load[appconfig.Config](path)
if err != nil {
    return err
}

if err := cfg.Validate(); err != nil {
    return err
}

// Pass cfg or its values into the application's runtime components.
```

## File discovery

When the explicit path passed to `ResolvePath` is non-empty, it is returned
unchanged and takes precedence over default discovery. The file is opened by
`Load`; an invalid or unreadable explicit path therefore produces an error
rather than falling back to a default.

When no explicit path is provided, discovery is relative to the process's
current working directory and checks these two locations:

1. `./{appName}.toml`
2. `./.config/{appName}.toml`

Exactly one must exist. If neither exists, `ResolvePath` returns an error that
matches `configreader.ErrNoConfigFile`. If both exist, it returns an error that
matches `configreader.ErrMultipleConfigFiles`. Existing candidates must be
regular files; symbolic links to regular files are accepted.

`appName` must be a single filename component, without a path separator. Do
not include the `.toml` extension.

## Decoding and validation

`Load[T]` reads and parses the file once, decoding it into the supplied type.
Unknown TOML fields are rejected to catch misspellings and stale keys. The
application remains responsible for checking required values, ranges, valid
combinations, and application-specific defaults.

For example, a plain Go `string` field that is absent from TOML has its zero
value (`""`). `Load` does not infer that a field is required merely because it
is present in the struct. Enforce required fields in the app's `Validate`
method or another app-owned validation function.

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
