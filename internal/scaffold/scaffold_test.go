package scaffold

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerate(t *testing.T) {
	for _, framework := range SupportedFrameworks() {
		t.Run(framework, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), "sample-app")
			cfg := Config{
				ProjectName: "sample-app",
				ModulePath:  "github.com/acme/sample-app",
				TargetDir:   target,
				Framework:   framework,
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
				"internal/server/router.go",
			}

			for _, file := range expected {
				path := filepath.Join(target, file)
				if _, err := os.Stat(path); err != nil {
					t.Fatalf("expected file %s to exist: %v", file, err)
				}
			}

			readme, err := os.ReadFile(filepath.Join(target, "README.md"))
			if err != nil {
				t.Fatalf("failed to read README: %v", err)
			}
			if !strings.Contains(string(readme), "Framework: **"+framework+"**") {
				t.Fatalf("README should include framework %q", framework)
			}
		})
	}
}
