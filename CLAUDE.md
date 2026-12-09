# tomlconfig

`devbox run -- task check` runs every check: vet, golangci-lint (with exhaustruct,
which requires every field in every struct literal, and exhaustive, which requires
every constant of an enum in each switch on it), the custom analyzers and the
tests.

The tasks and linter settings come from go-preset-ianf-strict-2
(`~/projects/go/presets/ianf-strict-2`): each task in `Taskfile.yml` runs the
preset's task of the same name from its `Taskfile.project.yml`, and golangci-lint
reads the preset's `.config/.golangci.yml`. Change a check there, not here.

The custom analyzers the preset runs (in `~/projects/go/custom-analyzers` and
`~/projects/go/presets`)
aren't published yet. Until they are, `go.work` (not committed, a symlink to `../shared.go.work`, the workspace the Go projects in `~/projects/go` share) lists their
modules, and the preset's `analyze` task runs each with `go run` on `./...`.
