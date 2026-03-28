package main

import (
	"bytes"
	"errors"
	"os"
	"os/user"
	"strings"
	"testing"
	"time"

	"github.com/AbiXnash/gos/internal/scaffold"
)

func envMap(values map[string]string) envGetter {
	return func(k string) string { return values[k] }
}

func userFn(name string, err error) userLookup {
	return func() (*user.User, error) {
		if err != nil {
			return nil, err
		}
		return &user.User{Username: name}, nil
	}
}

func TestRunHelpAndUnknown(t *testing.T) {
	var out bytes.Buffer
	var errBuf bytes.Buffer

	if code := run([]string{"help"}, &out, &errBuf, func(scaffold.Config) error { return nil }, envMap(nil), userFn("", errors.New("x"))); code != 0 {
		t.Fatalf("help expected code 0, got %d", code)
	}
	if !strings.Contains(out.String(), "Supported frameworks") {
		t.Fatalf("expected supported frameworks in help output")
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"badcmd"}, &out, &errBuf, func(scaffold.Config) error { return nil }, envMap(nil), userFn("", errors.New("x"))); code != 1 {
		t.Fatalf("unknown command expected code 1, got %d", code)
	}
	if !strings.Contains(errBuf.String(), "unknown command") {
		t.Fatalf("expected unknown command error")
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{}, &out, &errBuf, func(scaffold.Config) error { return nil }, envMap(nil), userFn("", errors.New("x"))); code != 1 {
		t.Fatalf("empty args expected code 1, got %d", code)
	}
}

func TestRunInitSuccess(t *testing.T) {
	var out bytes.Buffer
	var errBuf bytes.Buffer

	var gotCfg scaffold.Config
	gen := func(cfg scaffold.Config) error {
		gotCfg = cfg
		return nil
	}

	code := run(
		[]string{"init", "api-service", "-framework", "gin", "-dir", "/tmp", "-force"},
		&out,
		&errBuf,
		gen,
		envMap(map[string]string{"TERM": "dumb", "GITHUB_USER": "abx"}),
		userFn("ignored", nil),
	)
	if code != 0 {
		t.Fatalf("init expected code 0, got %d, err=%s", code, errBuf.String())
	}
	if gotCfg.ProjectName != "api-service" || gotCfg.Framework != scaffold.FrameworkGin {
		t.Fatalf("unexpected cfg: %+v", gotCfg)
	}
	if gotCfg.ModulePath != "github.com/abx/api-service" {
		t.Fatalf("unexpected module: %s", gotCfg.ModulePath)
	}
	if !strings.Contains(out.String(), "Scaffolding project ... done") {
		t.Fatalf("expected spinner completion output")
	}
}

func TestRunInitFlagFirstSuccess(t *testing.T) {
	var out bytes.Buffer
	var errBuf bytes.Buffer
	gen := func(cfg scaffold.Config) error {
		if cfg.ProjectName != "proj" {
			t.Fatalf("expected project proj, got %s", cfg.ProjectName)
		}
		return nil
	}

	code := run(
		[]string{"init", "-framework", "echo", "-dir", "/tmp", "proj"},
		&out,
		&errBuf,
		gen,
		envMap(map[string]string{"TERM": "dumb", "GOS_MODULE_BASE": "github.com/acme"}),
		userFn("ignored", nil),
	)
	if code != 0 {
		t.Fatalf("expected code 0, got %d, err=%s", code, errBuf.String())
	}
}

func TestRunInitWithExplicitModule(t *testing.T) {
	var out bytes.Buffer
	var errBuf bytes.Buffer
	gen := func(cfg scaffold.Config) error {
		if cfg.ModulePath != "github.com/custom/proj" {
			t.Fatalf("expected explicit module, got %s", cfg.ModulePath)
		}
		return nil
	}

	code := run(
		[]string{"init", "proj", "-module", "github.com/custom/proj"},
		&out,
		&errBuf,
		gen,
		envMap(map[string]string{"TERM": "dumb"}),
		userFn("ignored", nil),
	)
	if code != 0 {
		t.Fatalf("expected code 0, got %d, err=%s", code, errBuf.String())
	}
}

func TestRunInitFailures(t *testing.T) {
	cases := [][]string{
		{"init"},
		{"init", "-framework", "bad", "proj"},
		{"init", "proj", "extra"},
		{"init", "--bad-flag"},
		{"init", "proj", "--bad-flag"},
		{"init", "---"},
		{"init", "_"},
		{"init", "-dir", "/tmp"},
		{"init", "-dir", "/tmp", "__"},
		{"init", "-dir", "/tmp", "a", "b"},
	}

	for _, args := range cases {
		t.Run(strings.Join(args, "_"), func(t *testing.T) {
			var out bytes.Buffer
			var errBuf bytes.Buffer
			code := run(args, &out, &errBuf, func(scaffold.Config) error { return nil }, envMap(map[string]string{"TERM": "dumb"}), userFn("", errors.New("x")))
			if code != 1 {
				t.Fatalf("expected code 1, got %d", code)
			}
			if errBuf.Len() == 0 {
				t.Fatalf("expected stderr output")
			}
		})
	}

	var out bytes.Buffer
	var errBuf bytes.Buffer
	code := run([]string{"init", "proj"}, &out, &errBuf, func(scaffold.Config) error { return errors.New("boom") }, envMap(map[string]string{"TERM": "dumb"}), userFn("abx", nil))
	if code != 1 || !strings.Contains(errBuf.String(), "generation failed") {
		t.Fatalf("expected generation failure, code=%d stderr=%q", code, errBuf.String())
	}

	originalPathAbs := pathAbs
	defer func() { pathAbs = originalPathAbs }()
	pathAbs = func(string) (string, error) { return "", errors.New("abs failed") }

	out.Reset()
	errBuf.Reset()
	code = run([]string{"init", "proj"}, &out, &errBuf, func(scaffold.Config) error { return nil }, envMap(map[string]string{"TERM": "dumb"}), userFn("abx", nil))
	if code != 1 || !strings.Contains(errBuf.String(), "resolve output directory") {
		t.Fatalf("expected abs failure, code=%d stderr=%q", code, errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	code = run([]string{"init", "-h"}, &out, &errBuf, func(scaffold.Config) error { return nil }, envMap(map[string]string{"TERM": "dumb"}), userFn("abx", nil))
	if code != 1 || !strings.Contains(errBuf.String(), "Usage:") {
		t.Fatalf("expected usage on -h parse error, code=%d stderr=%q", code, errBuf.String())
	}
}

func TestDefaultModulePathAndHelpers(t *testing.T) {
	if got := defaultModulePath("payments", envMap(map[string]string{"GOS_MODULE_BASE": "github.com/acme"}), userFn("ignored", nil)); got != "github.com/acme/payments" {
		t.Fatalf("unexpected base module path: %s", got)
	}

	if got := defaultModulePath("payments", envMap(map[string]string{"GITHUB_USER": "My User!!"}), userFn("ignored", nil)); got != "github.com/my-user/payments" {
		t.Fatalf("unexpected github user module path: %s", got)
	}

	if got := defaultModulePath("payments", envMap(map[string]string{}), userFn("DOMAIN\\Real.User", nil)); got != "github.com/real.user/payments" {
		t.Fatalf("unexpected os user module path: %s", got)
	}

	if got := defaultModulePath("payments", envMap(map[string]string{}), userFn("", errors.New("x"))); got != "github.com/your-org/payments" {
		t.Fatalf("unexpected fallback module path: %s", got)
	}

	if got := sanitizeProjectName("  My Service  "); got != "my-service" {
		t.Fatalf("unexpected sanitizeProjectName: %s", got)
	}
	if got := sanitizeModuleSegment("  __Abi X!!__  "); got != "abi-x" {
		t.Fatalf("unexpected sanitizeModuleSegment: %s", got)
	}
	if got := lastPathPart("a/b/c"); got != "c" {
		t.Fatalf("unexpected lastPathPart: %s", got)
	}
	if got := lastPathPart("DOM\\user"); got != "user" {
		t.Fatalf("unexpected lastPathPart windows: %s", got)
	}
}

func TestUIStyleAndSpinner(t *testing.T) {
	var out bytes.Buffer
	u := newUI(&out, envMap(map[string]string{"TERM": "xterm"}))
	if !u.colors {
		t.Fatalf("expected colors enabled")
	}
	u.Header("gos")
	u.Info("Project", "a")
	u.Success("Created", "/tmp/a")
	if !strings.Contains(out.String(), "\x1b[") {
		t.Fatalf("expected ANSI styles in output")
	}

	out.Reset()
	if err := runWithSpinner(&out, "Work", false, func() error { return nil }); err != nil {
		t.Fatalf("runWithSpinner no-anim failed: %v", err)
	}
	if !strings.Contains(out.String(), "Work ... done") {
		t.Fatalf("expected completion line in no-anim mode")
	}

	out.Reset()
	if err := runWithSpinner(&out, "Work", false, func() error { return errors.New("x") }); err == nil {
		t.Fatalf("expected no-anim error")
	}

	out.Reset()
	if err := runWithSpinner(&out, "Work", true, func() error { return nil }); err != nil {
		t.Fatalf("runWithSpinner immediate anim failed: %v", err)
	}
	if !strings.Contains(out.String(), "... done") {
		t.Fatalf("expected completion line in immediate anim mode")
	}

	out.Reset()
	if err := runWithSpinner(&out, "Work", true, func() error {
		time.Sleep(120 * time.Millisecond)
		return nil
	}); err != nil {
		t.Fatalf("runWithSpinner anim failed: %v", err)
	}
	if !strings.Contains(out.String(), "... done") {
		t.Fatalf("expected completion line in anim mode")
	}

	out.Reset()
	if err := runWithSpinner(&out, "Work", true, func() error { return errors.New("x") }); err == nil {
		t.Fatalf("expected spinner error")
	}
}

func TestMainWrapper(t *testing.T) {
	originalArgs := os.Args
	originalExit := exitProcess
	originalGenerate := generateProject
	originalGetEnv := getEnv
	originalCurrentUser := currentUser
	originalPathAbs := pathAbs
	defer func() {
		os.Args = originalArgs
		exitProcess = originalExit
		generateProject = originalGenerate
		getEnv = originalGetEnv
		currentUser = originalCurrentUser
		pathAbs = originalPathAbs
	}()

	type exitPanic struct{ code int }
	exitProcess = func(code int) { panic(exitPanic{code: code}) }
	generateProject = func(scaffold.Config) error { return nil }
	getEnv = envMap(map[string]string{"TERM": "dumb"})
	currentUser = userFn("abx", nil)
	os.Args = []string{"gos", "help"}

	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("expected exit panic")
		}
		if e, ok := r.(exitPanic); !ok || e.code != 0 {
			t.Fatalf("unexpected panic: %#v", r)
		}
	}()

	main()
}

func TestSortedKeys(t *testing.T) {
	m := map[string]int{"z": 1, "a": 2, "m": 3}
	keys := sortedKeys(m)
	joined := strings.Join(keys, ",")
	if joined != "a,m,z" {
		t.Fatalf("unexpected sorted keys: %s", joined)
	}
}
