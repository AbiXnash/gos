package scaffold

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	ProjectName string
	ModulePath  string
	TargetDir   string
	Force       bool
}

func Generate(cfg Config) error {
	if err := cfg.validate(); err != nil {
		return err
	}

	if err := ensureTargetDir(cfg.TargetDir, cfg.Force); err != nil {
		return err
	}

	repl := strings.NewReplacer(
		"{{PROJECT_NAME}}", cfg.ProjectName,
		"{{MODULE_PATH}}", cfg.ModulePath,
	)

	for path, raw := range files {
		resolved := filepath.Join(cfg.TargetDir, path)
		if err := os.MkdirAll(filepath.Dir(resolved), 0o755); err != nil {
			return fmt.Errorf("create parent dir for %s: %w", path, err)
		}

		content := repl.Replace(raw)
		if err := os.WriteFile(resolved, []byte(content), 0o644); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}

	return nil
}

func (c Config) validate() error {
	if strings.TrimSpace(c.ProjectName) == "" {
		return errors.New("project name cannot be empty")
	}
	if strings.TrimSpace(c.ModulePath) == "" {
		return errors.New("module path cannot be empty")
	}
	if strings.TrimSpace(c.TargetDir) == "" {
		return errors.New("target directory cannot be empty")
	}
	return nil
}

func ensureTargetDir(dir string, force bool) error {
	_, err := os.Stat(dir)
	if err == nil {
		if !force {
			return fmt.Errorf("target directory already exists: %s (use -force to overwrite)", dir)
		}
		if err := os.RemoveAll(dir); err != nil {
			return fmt.Errorf("clear target directory: %w", err)
		}
	}
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("inspect target directory: %w", err)
	}
	return os.MkdirAll(dir, 0o755)
}
