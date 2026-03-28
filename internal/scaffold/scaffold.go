package scaffold

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var (
	osStat      = os.Stat
	osMkdirAll  = os.MkdirAll
	osRemoveAll = os.RemoveAll
	osWriteFile = os.WriteFile
)

const (
	FrameworkStdlib = "stdlib"
	FrameworkGin    = "gin"
	FrameworkEcho   = "echo"
	FrameworkFiber  = "fiber"
)

type Config struct {
	ProjectName string
	ModulePath  string
	TargetDir   string
	Framework   string
	Force       bool
}

func Generate(cfg Config) error {
	if err := cfg.validate(); err != nil {
		return err
	}
	framework, _ := NormalizeFramework(cfg.Framework)
	cfg.Framework = framework

	if err := ensureTargetDir(cfg.TargetDir, cfg.Force); err != nil {
		return err
	}

	repl := strings.NewReplacer(
		"{{PROJECT_NAME}}", cfg.ProjectName,
		"{{MODULE_PATH}}", cfg.ModulePath,
		"{{FRAMEWORK}}", cfg.Framework,
	)

	selectedFrameworkFiles, ok := frameworkFiles[cfg.Framework]
	if !ok {
		return fmt.Errorf("framework templates missing for %q", cfg.Framework)
	}

	all := make(map[string]string, len(commonFiles)+len(selectedFrameworkFiles))
	for path, raw := range commonFiles {
		all[path] = raw
	}
	for path, raw := range selectedFrameworkFiles {
		all[path] = raw
	}

	paths := make([]string, 0, len(all))
	for path := range all {
		paths = append(paths, path)
	}
	sort.Strings(paths)

	for _, path := range paths {
		raw := all[path]
		resolved := filepath.Join(cfg.TargetDir, path)
		if err := osMkdirAll(filepath.Dir(resolved), 0o755); err != nil {
			return fmt.Errorf("create parent dir for %s: %w", path, err)
		}

		content := repl.Replace(raw)
		if err := osWriteFile(resolved, []byte(content), 0o644); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}

	return nil
}

func SupportedFrameworks() []string {
	frameworks := []string{FrameworkStdlib, FrameworkGin, FrameworkEcho, FrameworkFiber}
	sort.Strings(frameworks)
	return frameworks
}

func NormalizeFramework(value string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	switch normalized {
	case "", FrameworkStdlib, "std", "net/http", "nethttp":
		return FrameworkStdlib, nil
	case FrameworkGin:
		return FrameworkGin, nil
	case FrameworkEcho:
		return FrameworkEcho, nil
	case FrameworkFiber:
		return FrameworkFiber, nil
	default:
		return "", fmt.Errorf("unsupported framework %q (supported: %s)", value, strings.Join(SupportedFrameworks(), ", "))
	}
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
	if _, err := NormalizeFramework(c.Framework); err != nil {
		return err
	}
	return nil
}

func ensureTargetDir(dir string, force bool) error {
	cleanDir := filepath.Clean(dir)
	if force && (cleanDir == "/" || cleanDir == "." || cleanDir == "") {
		return fmt.Errorf("refusing to remove unsafe target directory: %s", dir)
	}

	_, err := osStat(dir)
	if err == nil {
		if !force {
			return fmt.Errorf("target directory already exists: %s (use -force to overwrite)", dir)
		}
		if err := osRemoveAll(dir); err != nil {
			return fmt.Errorf("clear target directory: %w", err)
		}
	}
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("inspect target directory: %w", err)
	}
	return osMkdirAll(dir, 0o755)
}
