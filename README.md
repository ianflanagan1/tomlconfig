# tomlconfig

A small Go module that turns the text of a TOML config file into an
application's own config type. It does no I/O: the application reads the file,
or uses [appconfig](https://github.com/ianflanagan1/appconfig), which finds and reads it.

The module deliberately does **not** own application configuration schemas or
business validation, and refuses default values: every key is required. Each importing application supplies a
parse function that turns the decoded TOML into its own config type, checking
it as it goes.

## Requirements

- Go 1.27 or later

## Install

```sh
go get github.com/ianflanagan1/tomlconfig
```

## Usage

Define the parser in the importing application: a `tomlconfig.ParseFunc[T]`,
which receives the decoded TOML as `tomlconfig.Data` and returns the app's
config or an error. Read values with `Data`'s accessors, so the parser needn't
know how TOML decodes: `String`, `Int`, `Float`, `Bool`, `DateTime`, `Date` and
`Table` for single values, and `Strings`, `Ints`, `Floats`, `Bools`,
`DateTimes`, `Dates` and `Tables` for arrays (`Tables` reads an array of tables
such as `[[servers]]`):

```go
package config

import (
    "errors"

    "github.com/ianflanagan1/tomlconfig"
)

type Config struct {
    Host string
}

func Parse(data tomlconfig.Data) (Config, error) {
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

An accessor returns an error matching `tomlconfig.ErrMissingKey` when the key
is absent and `tomlconfig.ErrWrongType` when its value, or an element of an
array, is of another type. Integers and floats are distinct: `Int` rejects
`1.0` and `Float` rejects `1`. `Float` also rejects `nan` and `inf`. `DateTime`
returns a `time.Time` and accepts only an offset date-time, such as
`2026-12-02T09:30:00+01:00` or `2026-12-02T08:30:00Z`: TOML's local date-times,
dates and times have no offset, so they name no instant. `Date` accepts only a
local date, such as `2026-12-25`, and returns a `tomlconfig.Date`, whose
`Year`, `Month` and `Day` compare with `==`; make one in a test with
`tomlconfig.DateFromParts`. Either error starts with the key's full path, with an index for an array element, such
as `server.port: wrong type, want integer` or `servers[1].host: missing key`.

To check a value as you read it, pass the accessor and your own check to
`tomlconfig.ParseKey`. It returns the accessor's error unchanged, and puts the
key's full path on your check's error, so the check needn't know which key it
was given:

```go
port, err := tomlconfig.ParseKey(server, "port", tomlconfig.Data.Int, parsePort)
// with parsePort returning errors.New("must be between 1 and 65535"), err reads
// "server.port: must be between 1 and 65535"
```

To test a parser, build its input with `tomlconfig.DataFromTOML`:

```go
data, err := tomlconfig.DataFromTOML("[server]\nhost = \"localhost\"\n")
```

Parse once during startup, passing the file's text and the parser:

```go
cfg, err := tomlconfig.Parse(text, config.Parse)
if err != nil {
    return err
}
```

To find and read the file the usual way, with a `--config` flag or a default
file named after the program, use [appconfig](https://github.com/ianflanagan1/appconfig).

## Decoding and validation

`tomlconfig.Parse` decodes the text once and hands the result to the parse
function. After the parser succeeds, `Parse` returns an error matching
`tomlconfig.ErrUnknownKey` that names every key in the file the parser never
read, such as `server.prot: unknown key`, so misspelt and stale keys are caught.
A table the parser never opened is named as a whole.

`Parse` also refuses a key the parser reads but can do without, with an error
matching `tomlconfig.ErrOptionalKey`, so a config file always shows every value in
force. Have the parser require the key, and let the file say there is nothing to
set, such as with `[]` or `""`. `Parse` can't see an optional key the file leaves
out.

To find those keys, `Parse` runs the parser again for each key, with that key's
value withheld, then with the key left out: if the parser still succeeds, it never
read the key, or can do without it. `Data`
itself records nothing, so reading one changes nothing. This asks two things of
a parser:

- It returns the same for the same `Data` and changes nothing outside itself,
  because it runs several times.
- It returns every error an accessor gives it. If it drops one, such as by using a
  default for any error at all, the key is rejected as unknown.

The application remains responsible for ranges and valid combinations.

## Developing

Run `devbox run -- task setup` once after cloning: it turns on the git
pre-commit hook in `.githooks/`. Before each commit the hook runs `task
pre-commit`, which applies the fixers (formatting, imports, `go mod tidy`),
then runs vet, golangci-lint, the custom analyzers and the unit tests, as
[go-preset-ianf-strict-2](https://github.com/ianflanagan1/go-preset-ianf-strict-2)
gives them, and adds the fixers' changes to the commit. Stage everything
first (`git add -A`): the hook refuses a commit that leaves changes unstaged
or files untracked. `devbox run -- task check` is CI's version: it changes
nothing, fails where a fixer would change a file, and would run integration
tests too, though there are none yet. `devbox run -- task --list` lists the rest.

To run parallel Claude Code sessions, each in its own worktree, start each with
`task pool:start` from the repository root. That needs the pool-worktrees
repository cloned at `~/projects/go/pool-worktrees`; the other tasks work
without it.

## Tests

From the module root:

```sh
go test ./...
```
