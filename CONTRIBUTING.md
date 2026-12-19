# Contributing to inferenced

Contributions are welcome. Keep pull requests focused, well-tested, and aligned with the existing architecture.

## Prerequisites

- **Go 1.26**
- **[Task](https://taskfile.dev)** (optional, wraps `go vet`, `golangci-lint`, and `ginkgo`)

Linters and test runners (`golangci-lint`, `ginkgo`) are pinned via Go tool directives in `go.mod`, so no separate global installs are needed.

## Local Development

```bash
task            # run vet, lint, and tests
task test       # run Ginkgo suites with the race detector
task lint       # run golangci-lint
task build      # build ./bin/inferenced
```

Or using standard `go` commands directly:

```bash
go build ./cmd/inferenced
go test -race ./...
go vet ./...
```

## Adding a Provider

- **OpenAI-wire endpoints** do not require Go code — configure them under `providers.openai_compatible` in `inferenced.yaml` (see [`inferenced.example.yaml`](inferenced.example.yaml)).
- **New native providers** should implement the `Provider` interface in a dedicated package/file under `internal/provider`, register with the provider registry, and include unit and streaming-parser tests.

## Pull Requests

1. Branch from `main` and keep commits small and descriptive.
2. Add or update tests covering your changes and verify `go test ./...` passes cleanly.
3. Update `README.md` or `inferenced.example.yaml` if you change CLI flags, config fields, or provider behavior.
