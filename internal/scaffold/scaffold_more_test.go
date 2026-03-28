package scaffold

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func resetScaffoldOSFns() {
	osStat = os.Stat
	osMkdirAll = os.MkdirAll
	osRemoveAll = os.RemoveAll
	osWriteFile = os.WriteFile
}

func TestConfigValidateErrors(t *testing.T) {
	cases := []Config{
		{ModulePath: "m", TargetDir: "/tmp", Framework: FrameworkStdlib},
		{ProjectName: "p", TargetDir: "/tmp", Framework: FrameworkStdlib},
		{ProjectName: "p", ModulePath: "m", Framework: FrameworkStdlib},
		{ProjectName: "p", ModulePath: "m", TargetDir: "/tmp", Framework: "bad"},
	}

	for i, cfg := range cases {
		t.Run(string(rune('a'+i)), func(t *testing.T) {
			if err := cfg.validate(); err == nil {
				t.Fatalf("expected validation error for cfg %+v", cfg)
			}
		})
	}
}

func TestGenerateNormalizesFrameworkAlias(t *testing.T) {
	target := filepath.Join(t.TempDir(), "sample-app")
	cfg := Config{
		ProjectName: "sample-app",
		ModulePath:  "github.com/acme/sample-app",
		TargetDir:   target,
		Framework:   "net/http",
	}
	if err := Generate(cfg); err != nil {
		t.Fatalf("Generate() with alias failed: %v", err)
	}

	mainFile, err := os.ReadFile(filepath.Join(target, "cmd/server/main.go"))
	if err != nil {
		t.Fatalf("failed reading generated main: %v", err)
	}
	if !strings.Contains(string(mainFile), "http.Server") {
		t.Fatalf("expected stdlib template from alias")
	}
}

func TestEnsureTargetDirSafetyAndForce(t *testing.T) {
	defer resetScaffoldOSFns()

	if err := ensureTargetDir("/", true); err == nil {
		t.Fatalf("expected unsafe dir error")
	}
	if err := ensureTargetDir(".", true); err == nil {
		t.Fatalf("expected unsafe dir error")
	}

	dir := filepath.Join(t.TempDir(), "existing")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "old.txt"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	if err := ensureTargetDir(dir, false); err == nil {
		t.Fatalf("expected existing dir error when force=false")
	}

	if err := ensureTargetDir(dir, true); err != nil {
		t.Fatalf("force cleanup failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "old.txt")); !os.IsNotExist(err) {
		t.Fatalf("expected old file to be removed")
	}

	osStat = func(string) (os.FileInfo, error) {
		return nil, errors.New("stat denied")
	}
	if err := ensureTargetDir("/any", false); err == nil || !strings.Contains(err.Error(), "inspect target directory") {
		t.Fatalf("expected inspect target directory error, got %v", err)
	}

	osStat = func(string) (os.FileInfo, error) { return nil, nil }
	osRemoveAll = func(string) error { return errors.New("rm failed") }
	if err := ensureTargetDir("/force/path", true); err == nil || !strings.Contains(err.Error(), "clear target directory") {
		t.Fatalf("expected clear target directory error, got %v", err)
	}

	osStat = func(string) (os.FileInfo, error) { return nil, os.ErrNotExist }
	osMkdirAll = func(string, os.FileMode) error { return errors.New("mkdir failed") }
	if err := ensureTargetDir("/make/path", false); err == nil || !strings.Contains(err.Error(), "mkdir failed") {
		t.Fatalf("expected mkdir failure, got %v", err)
	}
}

func TestGenerateWriteAndMkdirFailures(t *testing.T) {
	defer resetScaffoldOSFns()

	cfg := Config{
		ProjectName: "sample-app",
		ModulePath:  "github.com/acme/sample-app",
		TargetDir:   filepath.Join(t.TempDir(), "sample-app"),
		Framework:   FrameworkStdlib,
	}

	targetDir := cfg.TargetDir
	osMkdirAll = func(path string, mode os.FileMode) error {
		if path == targetDir {
			return os.MkdirAll(path, mode)
		}
		return errors.New("mkdir failed")
	}
	if err := Generate(cfg); err == nil || !strings.Contains(err.Error(), "create parent dir") {
		t.Fatalf("expected mkdir generate failure, got %v", err)
	}

	resetScaffoldOSFns()
	cfg.TargetDir = filepath.Join(t.TempDir(), "sample-app-write-fail")
	osWriteFile = func(string, []byte, os.FileMode) error { return errors.New("write failed") }
	if err := Generate(cfg); err == nil || !strings.Contains(err.Error(), "write ") {
		t.Fatalf("expected write generate failure, got %v", err)
	}
}

func TestGenerateMissingFrameworkTemplates(t *testing.T) {
	original := frameworkFiles[FrameworkStdlib]
	delete(frameworkFiles, FrameworkStdlib)
	defer func() {
		frameworkFiles[FrameworkStdlib] = original
	}()

	cfg := Config{
		ProjectName: "sample-app",
		ModulePath:  "github.com/acme/sample-app",
		TargetDir:   filepath.Join(t.TempDir(), "sample-app"),
		Framework:   FrameworkStdlib,
	}

	if err := Generate(cfg); err == nil || !strings.Contains(err.Error(), "templates missing") {
		t.Fatalf("expected missing templates error, got %v", err)
	}
}

func TestGenerateValidationAndExistingDirErrors(t *testing.T) {
	if err := Generate(Config{}); err == nil {
		t.Fatalf("expected validation error from Generate")
	}

	target := filepath.Join(t.TempDir(), "exists")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}

	cfg := Config{
		ProjectName: "p",
		ModulePath:  "m",
		TargetDir:   target,
		Framework:   FrameworkStdlib,
		Force:       false,
	}
	if err := Generate(cfg); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("expected existing directory error, got %v", err)
	}
}
