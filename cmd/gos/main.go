package main

import (
	"flag"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"time"

	"github.com/AbiXnash/gos/internal/scaffold"
)

const usageText = `gos - create a Go starter project

Usage:
  gos init <project-name> [flags]

Flags:
  -module string   Go module path (default: auto-detected from env/user)
  -dir string      Output directory (default: current directory)
  -force           Overwrite an existing project directory

Examples:
  gos init api-service
  gos init api-service -module github.com/acme/api-service
  gos init api-service -dir ~/code -force
`

func main() {
	if len(os.Args) < 2 {
		printUsageAndExit(1)
	}

	switch os.Args[1] {
	case "init":
		handleInit(os.Args[2:])
	case "-h", "--help", "help":
		printUsageAndExit(0)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		printUsageAndExit(1)
	}
}

func handleInit(args []string) {
	ui := newUI()

	fs := flag.NewFlagSet("init", flag.ExitOnError)
	module := fs.String("module", "", "Go module path")
	outputDir := fs.String("dir", ".", "output directory")
	force := fs.Bool("force", false, "overwrite existing project")

	fs.Usage = func() {
		fmt.Fprint(os.Stderr, usageText)
	}

	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "missing <project-name>")
		printUsageAndExit(1)
	}

	var projectName string
	if strings.HasPrefix(args[0], "-") {
		_ = fs.Parse(args)
		if fs.NArg() < 1 {
			fmt.Fprintln(os.Stderr, "missing <project-name>")
			printUsageAndExit(1)
		}
		projectName = sanitizeProjectName(fs.Arg(0))
		if fs.NArg() > 1 {
			fmt.Fprintln(os.Stderr, "too many arguments")
			printUsageAndExit(1)
		}
	} else {
		projectName = sanitizeProjectName(args[0])
		_ = fs.Parse(args[1:])
		if fs.NArg() > 0 {
			fmt.Fprintln(os.Stderr, "too many arguments")
			printUsageAndExit(1)
		}
	}

	if projectName == "" {
		fmt.Fprintln(os.Stderr, "invalid project name")
		os.Exit(1)
	}

	resolvedModule := strings.TrimSpace(*module)
	if resolvedModule == "" {
		resolvedModule = defaultModulePath(projectName)
	}

	baseDir, err := filepath.Abs(*outputDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to resolve output directory: %v\n", err)
		os.Exit(1)
	}

	targetDir := filepath.Join(baseDir, projectName)
	cfg := scaffold.Config{
		ProjectName: projectName,
		ModulePath:  resolvedModule,
		TargetDir:   targetDir,
		Force:       *force,
	}

	ui.Header("gos")
	ui.Info("Project", projectName)
	ui.Info("Module", resolvedModule)
	ui.Info("Target", targetDir)

	if err := runWithSpinner("Scaffolding project", func() error {
		return scaffold.Generate(cfg)
	}); err != nil {
		fmt.Fprintf(os.Stderr, "generation failed: %v\n", err)
		os.Exit(1)
	}

	ui.Success("Created", targetDir)
	fmt.Println("Next steps:")
	fmt.Printf("  cd %s\n", targetDir)
	fmt.Println("  go run ./cmd/server")
}

func sanitizeProjectName(name string) string {
	name = strings.TrimSpace(strings.ToLower(name))
	name = strings.ReplaceAll(name, " ", "-")
	return strings.Trim(name, "-_")
}

func defaultModulePath(projectName string) string {
	base := strings.TrimSpace(os.Getenv("GOS_MODULE_BASE"))
	if base != "" {
		return strings.TrimSuffix(base, "/") + "/" + projectName
	}

	ghUser := sanitizeModuleSegment(os.Getenv("GITHUB_USER"))
	if ghUser != "" {
		return "github.com/" + ghUser + "/" + projectName
	}

	currentUser, err := user.Current()
	if err == nil {
		username := currentUser.Username
		if idx := strings.LastIndex(username, "\\"); idx >= 0 {
			username = username[idx+1:]
		}
		if idx := strings.LastIndex(username, "/"); idx >= 0 {
			username = username[idx+1:]
		}
		username = sanitizeModuleSegment(username)
		if username != "" {
			return "github.com/" + username + "/" + projectName
		}
	}

	return "github.com/your-org/" + projectName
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

type ui struct {
	colors bool
}

func newUI() ui {
	term := strings.TrimSpace(os.Getenv("TERM"))
	return ui{
		colors: os.Getenv("NO_COLOR") == "" && term != "" && term != "dumb",
	}
}

func (u ui) Header(name string) {
	fmt.Printf("\n%s\n", u.style("1;36", "== "+name+" =="))
}

func (u ui) Info(label, value string) {
	fmt.Printf("%s %s\n", u.style("2;37", label+":"), value)
}

func (u ui) Success(label, value string) {
	fmt.Printf("%s %s\n", u.style("1;32", label+":"), value)
}

func (u ui) style(code, text string) string {
	if !u.colors {
		return text
	}
	return "\x1b[" + code + "m" + text + "\x1b[0m"
}

func runWithSpinner(message string, fn func() error) error {
	done := make(chan error, 1)
	go func() {
		done <- fn()
	}()

	frames := []string{"|", "/", "-", `\`}
	ticker := time.NewTicker(90 * time.Millisecond)
	defer ticker.Stop()

	i := 0
	for {
		select {
		case err := <-done:
			fmt.Printf("\r%s ... done\n", message)
			return err
		case <-ticker.C:
			fmt.Printf("\r[%s] %s", frames[i%len(frames)], message)
			i++
		}
	}
}

func printUsageAndExit(code int) {
	fmt.Fprint(os.Stderr, usageText)
	os.Exit(code)
}
