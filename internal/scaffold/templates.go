package scaffold

var commonFiles = map[string]string{
	"README.md": `# {{PROJECT_NAME}}

Generated with **gos**.

Framework: **{{FRAMEWORK}}**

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
	".gitignore": `bin/
.env
`,
	".env.example": `PORT=8080
`,
	"Makefile": `run:
	go run ./cmd/server

build:
	go build ./...

test:
	go test ./...
`,
	"utils/logger.go": `package logger

import (
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var log = newLogger()

func newLogger() *zap.Logger {
	config := zap.NewDevelopmentConfig()
	config.Encoding = "console"
	config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	config.EncoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout("02 Jan 03:04:05 PM")

	logger, err := config.Build()
	if err != nil {
		fallbackConfig := zap.NewDevelopmentConfig()
		fallbackConfig.Encoding = "console"
		fallbackConfig.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		fallbackConfig.EncoderConfig.EncodeTime = func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
			enc.AppendString(t.Format("02 Jan 03:04:05 PM"))
		}

		logger, _ = fallbackConfig.Build()
	}

	return logger
}

func GetInstance() *zap.SugaredLogger {
	return log.Sugar()
}
`,
}

var frameworkFiles = map[string]map[string]string{
	FrameworkStdlib: {
		"go.mod": `module {{MODULE_PATH}}

go 1.22

require go.uber.org/zap v1.27.0
`,
		"cmd/server/main.go": `package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"{{MODULE_PATH}}/internal/server"
	logger "{{MODULE_PATH}}/utils"
)

var log = logger.GetInstance()

func main() {
	port := server.PortFromEnv("8080")
	handler := server.NewRouter()

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	go func() {
		log.Infow("server listening", "port", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalw("listen failed", "error", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Errorw("graceful shutdown failed", "error", err)
	}
}
`,
		"internal/server/router.go": `package server

import (
	"fmt"
	"net/http"
	"os"
	"strings"
)

func NewRouter() http.Handler {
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
	},
	FrameworkGin: {
		"go.mod": `module {{MODULE_PATH}}

go 1.22

require (
	github.com/gin-gonic/gin v1.10.0
	go.uber.org/zap v1.27.0
)
`,
		"cmd/server/main.go": `package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"{{MODULE_PATH}}/internal/server"
	logger "{{MODULE_PATH}}/utils"
)

var log = logger.GetInstance()

func main() {
	port := server.PortFromEnv("8080")
	router := server.NewRouter()

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	go func() {
		log.Infow("gin server listening", "port", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalw("listen failed", "error", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Errorw("graceful shutdown failed", "error", err)
	}
}
`,
		"internal/server/router.go": `package server

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

func NewRouter() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), gin.Logger())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "{{PROJECT_NAME}} is running")
	})

	return r
}

func PortFromEnv(defaultPort string) string {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		return defaultPort
	}
	return port
}
`,
	},
	FrameworkEcho: {
		"go.mod": `module {{MODULE_PATH}}

go 1.22

require (
	github.com/labstack/echo/v4 v4.13.4
	go.uber.org/zap v1.27.0
)
`,
		"cmd/server/main.go": `package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"{{MODULE_PATH}}/internal/server"
	logger "{{MODULE_PATH}}/utils"
)

var log = logger.GetInstance()

func main() {
	port := server.PortFromEnv("8080")
	e := server.NewRouter()

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      e,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	go func() {
		log.Infow("echo server listening", "port", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalw("listen failed", "error", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Errorw("graceful shutdown failed", "error", err)
	}
}
`,
		"internal/server/router.go": `package server

import (
	"net/http"
	"os"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func NewRouter() *echo.Echo {
	e := echo.New()
	e.Use(middleware.Logger(), middleware.Recover())

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	e.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "{{PROJECT_NAME}} is running")
	})

	return e
}

func PortFromEnv(defaultPort string) string {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		return defaultPort
	}
	return port
}
`,
	},
	FrameworkFiber: {
		"go.mod": `module {{MODULE_PATH}}

go 1.22

require (
	github.com/gofiber/fiber/v2 v2.52.9
	go.uber.org/zap v1.27.0
)
`,
		"cmd/server/main.go": `package main

import (
	"os"
	"os/signal"
	"syscall"

	"{{MODULE_PATH}}/internal/server"
	logger "{{MODULE_PATH}}/utils"
)

var log = logger.GetInstance()

func main() {
	port := server.PortFromEnv("8080")
	app := server.NewRouter()

	go func() {
		log.Infow("fiber server listening", "port", port)
		if err := app.Listen(":" + port); err != nil {
			log.Fatalw("listen failed", "error", err)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig

	if err := app.Shutdown(); err != nil {
		log.Errorw("graceful shutdown failed", "error", err)
	}
}
`,
		"internal/server/router.go": `package server

import (
	"os"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func NewRouter() *fiber.App {
	app := fiber.New()
	app.Use(logger.New(), recover.New())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "ok"})
	})

	app.Get("/", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).SendString("{{PROJECT_NAME}} is running")
	})

	return app
}

func PortFromEnv(defaultPort string) string {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		return defaultPort
	}
	return port
}
`,
	},
}
