# gos

`gos` is a universal Go starter-template CLI.

It generates a clean project layout with:
- configurable module path
- dynamic default module path detection
- HTTP server with `/` and `/health`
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
gos init <project-name> [-module <module-path>] [-dir <output-dir>] [-force]
```

Examples:

```bash
gos init api-service
gos init api-service -module github.com/acme/api-service
gos init api-service -dir ~/code
gos init api-service -dir ~/code -force
gos init -dir ~/code -force api-service
```

Default module detection order:
- `-module` flag
- `GOS_MODULE_BASE` (for example `github.com/acme`)
- `GITHUB_USER` (for example `abx` => `github.com/abx/<project>`)
- current OS username
- fallback `github.com/your-org/<project>`

## Generated Structure

```text
<project-name>/
  cmd/server/main.go
  internal/server/handler.go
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
