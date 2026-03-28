package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/AbiXnash/gos/internal/scaffold"
)

const usageText = `gos - create a production-ready Go starter project

Usage:
  gos init <project-name> [flags]

Flags:
  -module string      Go module path (default: auto-detected from env/user)
  -framework string   Server framework: stdlib|gin|echo|fiber (default: stdlib)
  -dir string         Output directory (default: current directory)
  -force              Overwrite an existing project directory

Examples:
  gos init api-service
  gos init api-service -framework gin
  gos init api-service -module github.com/acme/api-service
  gos init -framework fiber -dir ~/code -force api-service
`

type envGetter func(string) string
type userLookup func() (*user.User, error)
type generator func(scaffold.Config) error

var (
	generateProject = scaffold.Generate
	getEnv          = os.Getenv
	currentUser     = user.Current
	exitProcess     = os.Exit
	pathAbs         = filepath.Abs
)

func main() {
	exitProcess(run(os.Args[1:], os.Stdout, os.Stderr, generateProject, getEnv, currentUser))
}

func run(args []string, stdout io.Writer, stderr io.Writer, gen generator, getenv envGetter, currentUser userLookup) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 1
	}

	switch args[0] {
	case "init":
		if err := runInit(args[1:], stdout, stderr, gen, getenv, currentUser); err != nil {
			fmt.Fprintln(stderr, err.Error())
			if errors.Is(err, flag.ErrHelp) || strings.Contains(err.Error(), "missing <project-name>") {
				printUsage(stderr)
			}
			return 1
		}
		return 0
	case "-h", "--help", "help":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command: %s\n\n", args[0])
		printUsage(stderr)
		return 1
	}
}

func runInit(args []string, stdout io.Writer, _ io.Writer, gen generator, getenv envGetter, currentUser userLookup) error {
	if len(args) < 1 {
		return errors.New("missing <project-name>")
	}

	flags := flag.NewFlagSet("init", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	module := flags.String("module", "", "Go module path")
	framework := flags.String("framework", scaffold.FrameworkStdlib, "Server framework")
	outputDir := flags.String("dir", ".", "output directory")
	force := flags.Bool("force", false, "overwrite existing project")

	var projectName string
	if strings.HasPrefix(args[0], "-") {
		if err := flags.Parse(args); err != nil {
			return err
		}
		if flags.NArg() < 1 {
			return errors.New("missing <project-name>")
		}
		if flags.NArg() > 1 {
			return errors.New("too many arguments")
		}
		projectName = sanitizeProjectName(flags.Arg(0))
	} else {
		projectName = sanitizeProjectName(args[0])
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		if flags.NArg() > 0 {
			return errors.New("too many arguments")
		}
	}

	if projectName == "" {
		return errors.New("invalid project name")
	}

	resolvedFramework, err := scaffold.NormalizeFramework(*framework)
	if err != nil {
		return fmt.Errorf("invalid -framework value: %w", err)
	}

	resolvedModule := strings.TrimSpace(*module)
	if resolvedModule == "" {
		resolvedModule = defaultModulePath(projectName, getenv, currentUser)
	}

	baseDir, err := pathAbs(*outputDir)
	if err != nil {
		return fmt.Errorf("failed to resolve output directory: %w", err)
	}

	targetDir := filepath.Join(baseDir, projectName)
	cfg := scaffold.Config{
		ProjectName: projectName,
		ModulePath:  resolvedModule,
		TargetDir:   targetDir,
		Framework:   resolvedFramework,
		Force:       *force,
	}

	ui := newUI(stdout, getenv)
	ui.Header("gos")
	ui.Info("Project", projectName)
	ui.Info("Module", resolvedModule)
	ui.Info("Framework", resolvedFramework)
	ui.Info("Target", targetDir)

	if err := runWithSpinner(stdout, "Scaffolding project", ui.animate, func() error {
		return gen(cfg)
	}); err != nil {
		return fmt.Errorf("generation failed: %w", err)
	}

	ui.Success("Created", targetDir)
	fmt.Fprintln(stdout, "Next steps:")
	fmt.Fprintf(stdout, "  cd %s\n", targetDir)
	fmt.Fprintln(stdout, "  go run ./cmd/server")

	return nil
}

func defaultModulePath(projectName string, getenv envGetter, currentUser userLookup) string {
	base := strings.TrimSpace(getenv("GOS_MODULE_BASE"))
	if base != "" {
		return strings.TrimSuffix(base, "/") + "/" + projectName
	}

	ghUser := sanitizeModuleSegment(getenv("GITHUB_USER"))
	if ghUser != "" {
		return "github.com/" + ghUser + "/" + projectName
	}

	if currentUser != nil {
		u, err := currentUser()
		if err == nil && u != nil {
			username := sanitizeModuleSegment(lastPathPart(u.Username))
			if username != "" {
				return "github.com/" + username + "/" + projectName
			}
		}
	}

	return "github.com/your-org/" + projectName
}

func sanitizeProjectName(name string) string {
	name = strings.TrimSpace(strings.ToLower(name))
	name = strings.ReplaceAll(name, " ", "-")
	return strings.Trim(name, "-_")
}

func sanitizeModuleSegment(value string) string {
	value = strings.TrimSpace(strings.ToLower(value))
	if value == "" {
		return ""
	}

	var b strings.Builder
	lastDash := false
	for _, r := range value {
		if r == ' ' || r == '/' || r == '\\' {
			if !lastDash {
				b.WriteByte('-')
				lastDash = true
			}
			continue
		}
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			b.WriteRune(r)
			lastDash = (r == '-')
		}
	}

	return strings.Trim(b.String(), "-_.")
}

func lastPathPart(value string) string {
	if idx := strings.LastIndex(value, "\\"); idx >= 0 {
		value = value[idx+1:]
	}
	if idx := strings.LastIndex(value, "/"); idx >= 0 {
		value = value[idx+1:]
	}
	return value
}

type ui struct {
	out     io.Writer
	colors  bool
	animate bool
}

func newUI(out io.Writer, getenv envGetter) ui {
	term := strings.TrimSpace(getenv("TERM"))
	noColor := getenv("NO_COLOR") != ""
	noAnim := getenv("GOS_NO_ANIMATION") != ""
	colors := !noColor && term != "" && term != "dumb"
	return ui{out: out, colors: colors, animate: !noAnim}
}

func (u ui) Header(name string) {
	fmt.Fprintf(u.out, "\n%s\n", u.style("1;36", "== "+name+" =="))
}

func (u ui) Info(label, value string) {
	fmt.Fprintf(u.out, "%s %s\n", u.style("2;37", label+":"), value)
}

func (u ui) Success(label, value string) {
	fmt.Fprintf(u.out, "%s %s\n", u.style("1;32", label+":"), value)
}

func (u ui) style(code, text string) string {
	if !u.colors {
		return text
	}
	return "\x1b[" + code + "m" + text + "\x1b[0m"
}

func runWithSpinner(out io.Writer, message string, animate bool, fn func() error) error {
	if !animate {
		if err := fn(); err != nil {
			return err
		}
		fmt.Fprintf(out, "%s ... done\n", message)
		return nil
	}

	done := make(chan error, 1)
	go func() {
		done <- fn()
	}()

	frames := []string{"|", "/", "-", `\\`}
	ticker := time.NewTicker(90 * time.Millisecond)
	defer ticker.Stop()

	i := 0
	for {
		select {
		case err := <-done:
			if err != nil {
				fmt.Fprint(out, "\r")
				return err
			}
			fmt.Fprintf(out, "\r%s ... done\n", message)
			return nil
		case <-ticker.C:
			fmt.Fprintf(out, "\r[%s] %s", frames[i%len(frames)], message)
			i++
		}
	}
}

func printUsage(out io.Writer) {
	fmt.Fprint(out, usageText)
	fmt.Fprintf(out, "Supported frameworks: %s\n", strings.Join(scaffold.SupportedFrameworks(), ", "))
}

func sortedKeys[K comparable, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return fmt.Sprint(keys[i]) < fmt.Sprint(keys[j])
	})
	return keys
}
