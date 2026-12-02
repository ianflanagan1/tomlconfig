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

Define the parser in the importing application: a `configreader.ParseFunc[T]`,
which receives the decoded TOML as `configreader.Data` and returns the app's
config or an error. Read values with `Data`'s accessors, so the parser needn't
know how TOML decodes: `String`, `Int`, `Float`, `Bool`, `DateTime`, `Date` and
`Table` for single values, and `Strings`, `Ints`, `Floats`, `Bools`,
`DateTimes`, `Dates` and `Tables` for arrays (`Tables` reads an array of tables
such as `[[servers]]`):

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
    server, err := data.Table("server")
    if err != nil {
        return Config{}, err
    }
    host, err := server.String("host")
    if err != nil {
        return Config{}, err
    }
    if host == "" {
        return Config{}, errors.New("server.host is required")
    }
    return Config{Host: host}, nil
}
```

An accessor returns an error matching `configreader.ErrMissingKey` when the key
is absent and `configreader.ErrWrongType` when its value, or an element of an
array, is of another type. Integers and floats are distinct: `Int` rejects
`1.0` and `Float` rejects `1`. `Float` also rejects `nan` and `inf`. `DateTime`
returns a `time.Time` and accepts only an offset date-time, such as
`2026-12-02T09:30:00+01:00` or `2026-12-02T08:30:00Z`: TOML's local date-times,
dates and times have no offset, so they name no instant. `Date` accepts only a
local date, such as `2026-12-25`, and returns a `configreader.Date`, whose
`Year`, `Month` and `Day` compare with `==`; make one in a test with
`configreader.DateFromParts`. Either error starts with the key's full path, with an index for an array element, such
as `server.port: wrong type, want integer` or `servers[1].host: missing key`.

To test a parser, build its input with `configreader.DataFromTOML`:

```go
data, err := configreader.DataFromTOML("[server]\nhost = \"localhost\"\n")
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
function. `Data` records every key the parser reads. After the parser succeeds,
`Load` returns an error matching `configreader.ErrUnknownKey` that names every
key in the file the parser never read, such as `server.prot: unknown key`, so
misspelt and stale keys are caught. A table the parser never opened is named as
a whole. The application remains responsible for required values, ranges, valid
combinations, and application-specific defaults.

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
