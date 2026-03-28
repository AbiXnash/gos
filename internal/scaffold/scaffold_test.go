package scaffold

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGenerate(t *testing.T) {
	target := filepath.Join(t.TempDir(), "sample-app")
	cfg := Config{
		ProjectName: "sample-app",
		ModulePath:  "github.com/acme/sample-app",
		TargetDir:   target,
	}

	if err := Generate(cfg); err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	expected := []string{
		"README.md",
		"go.mod",
		".gitignore",
		".env.example",
		"Makefile",
		"cmd/server/main.go",
		"internal/server/handler.go",
	}

	for _, file := range expected {
		path := filepath.Join(target, file)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("expected file %s to exist: %v", file, err)
		}
	}
}
