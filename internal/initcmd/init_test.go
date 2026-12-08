package initcmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitDryRunThenApply(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err := Run(Options{CWD: dir})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Applied || len(rep.Actions) != 4 {
		t.Fatalf("want 4 planned actions and no write, got %+v", rep)
	}
	if _, statErr := os.Stat(filepath.Join(dir, ".golangci.yml")); !os.IsNotExist(statErr) {
		t.Fatal("dry run must not write")
	}
	rep, err = Run(Options{CWD: dir, Apply: true})
	if err != nil || !rep.Applied {
		t.Fatalf("apply failed: %v %+v", err, rep)
	}
	for _, f := range []string{".golangci.yml", "justfile", ".gitignore", filepath.Join(".gorail", "project.json")} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}
	cfg, readErr := os.ReadFile(filepath.Join(dir, ".golangci.yml"))
	if readErr != nil {
		t.Fatal(readErr)
	}
	if !strings.Contains(string(cfg), "local-prefixes") || !strings.Contains(string(cfg), "- x") {
		t.Errorf("goimports local-prefixes must be the module path, got:\n%s", cfg)
	}
	rep, _ = Run(Options{CWD: dir})
	for _, a := range rep.Actions {
		if a.Op != "skip-exists" {
			t.Errorf("want skip-exists, got %+v", a)
		}
	}
	rep, _ = Run(Options{CWD: dir, Force: true})
	for _, a := range rep.Actions {
		if a.Op != "overwrite" {
			t.Errorf("want overwrite, got %+v", a)
		}
	}
}

func TestInitCIAndErrors(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err := Run(Options{CWD: dir, CI: "github"})
	if err != nil || len(rep.Actions) != 5 {
		t.Fatalf("want the CI action: %v %+v", err, rep)
	}
	if _, err := Run(Options{CWD: dir, CI: "gitlab"}); err == nil {
		t.Fatal("want an error for an unsupported CI")
	}
	if _, err := Run(Options{CWD: t.TempDir()}); err == nil {
		t.Fatal("want an error without go.mod")
	}
}
