package main

import "testing"

func TestDefaultModulePathFromBase(t *testing.T) {
	t.Setenv("GOS_MODULE_BASE", "github.com/acme")
	t.Setenv("GITHUB_USER", "")

	got := defaultModulePath("payments")
	want := "github.com/acme/payments"
	if got != want {
		t.Fatalf("defaultModulePath() = %q, want %q", got, want)
	}
}

func TestDefaultModulePathFromGitHubUser(t *testing.T) {
	t.Setenv("GOS_MODULE_BASE", "")
	t.Setenv("GITHUB_USER", "My User!!")

	got := defaultModulePath("payments")
	want := "github.com/my-user/payments"
	if got != want {
		t.Fatalf("defaultModulePath() = %q, want %q", got, want)
	}
}

func TestSanitizeModuleSegment(t *testing.T) {
	got := sanitizeModuleSegment("  __Abi X!!__  ")
	want := "abi-x"
	if got != want {
		t.Fatalf("sanitizeModuleSegment() = %q, want %q", got, want)
	}
}
