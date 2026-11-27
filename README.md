# gos

`gos` is a universal Go starter-template CLI.

It generates a clean project layout with:
- configurable module path
- dynamic default module path detection
- multiple frameworks: `stdlib`, `gin`, `echo`, `fiber`
- a zap logger in `utils/logger.go` (the one from [event-manager](https://github.com/AbiXnash/event-manager))
- graceful shutdown
- `.env.example`, `.gitignore`, `Makefile`

## Install

```bash
go install github.com/AbiXnash/gos/cmd/gos@latest
```

For local development in this repo:

```bash
go build -o ./bin/gos ./cmd/gos
```

## Usage

```bash
gos init <project-name> [-framework <stdlib|gin|echo|fiber>] [-module <module-path>] [-dir <output-dir>] [-force]
```

Examples:

```bash
gos init api-service
gos init api-service -module github.com/acme/api-service
gos init api-service -framework gin
gos init api-service -framework echo
gos init api-service -framework fiber
gos init api-service -dir ~/code
gos init api-service -dir ~/code -force
gos init -dir ~/code -force api-service
```

Default module detection order:
- `-module` flag
- `GOS_MODULE_BASE` (for example `github.com/acme`)
- `GITHUB_USER` (for example `abx` => `github.com/abx/<project>`)
- current OS username (`github.com/<user>/<project>`)
- fallback `github.com/your-org/<project>`

## Generated Structure

```text
<project-name>/
  cmd/server/main.go
  internal/server/router.go
  utils/logger.go
  .env.example
  .gitignore
  Makefile
  go.mod
  README.md
```

## Develop gos

```bash
go test ./...
go run ./cmd/gos init demo-service -dir /tmp -force
```

## Coverage

```bash
GOCACHE=/tmp/gocache go test ./... -cover
```
