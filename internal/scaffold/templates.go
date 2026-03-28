package scaffold

var files = map[string]string{
	"README.md": `# {{PROJECT_NAME}}

Generated with **gos**.

## Run

` + "```bash" + `
go run ./cmd/server
` + "```" + `

## Build

` + "```bash" + `
go build ./...
` + "```" + `

## Test

` + "```bash" + `
go test ./...
` + "```" + `
`,
	"go.mod": `module {{MODULE_PATH}}

go 1.22
`,
	".gitignore": `bin/
.env
`,
	".env.example": `PORT=8080
`,
	"cmd/server/main.go": `package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"{{MODULE_PATH}}/internal/server"
)

func main() {
	port := server.PortFromEnv("8080")
	handler := server.NewHandler()

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	go func() {
		log.Printf("server listening on :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
`,
	"internal/server/handler.go": `package server

import (
	"fmt"
	"net/http"
	"os"
	"strings"
)

func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(` + "`" + `{"status":"ok"}` + "`" + `))
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, "{{PROJECT_NAME}} is running")
	})

	return mux
}

func PortFromEnv(defaultPort string) string {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		return defaultPort
	}
	return port
}
`,
	"Makefile": `run:
	go run ./cmd/server

build:
	go build ./...

test:
	go test ./...
`,
}
