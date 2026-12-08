package scaffold

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestKindsCreateExpectedTrees(t *testing.T) {
	for _, kind := range Kinds {
		dir := t.TempDir()
		rep, err := Run(Options{Kind: kind, Name: "demo", Parent: dir})
		if err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		common := []string{".golangci.yml", "justfile", ".gitignore", ".gorail/project.json"}
		if kind == "workspace" {
			common = append(common, "go.work") // pas de go.mod racine : go.work + modules app/lib
		} else {
			common = append(common, "go.mod")
		}
		for _, f := range common {
			if _, err := os.Stat(filepath.Join(rep.Dir, f)); err != nil {
				t.Errorf("%s: missing %s", kind, f)
			}
		}
	}
}

func TestGeneratedProjectsBuild(t *testing.T) {
	for _, kind := range []string{"cli", "lib", "service"} {
		dir := t.TempDir()
		rep, err := Run(Options{Kind: kind, Name: "demo", Parent: dir, Module: "github.com/benoitpetit/demo"})
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(context.Background(), "go", "test", "./...")
		cmd.Dir = rep.Dir
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", kind, err, b)
		}
	}
	dir := t.TempDir()
	rep, err := Run(Options{Kind: "workspace", Name: "demo", Parent: dir})
	if err != nil {
		t.Fatal(err)
	}
	for _, sub := range []string{"app", "lib"} {
		cmd := exec.CommandContext(context.Background(), "go", "test", "./...")
		cmd.Dir = filepath.Join(rep.Dir, sub)
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("workspace/%s: %v\n%s", sub, err, b)
		}
	}
}

func TestScaffoldRefusesBadInput(t *testing.T) {
	dir := t.TempDir()
	if _, err := Run(Options{Kind: "nope", Name: "x", Parent: dir}); err == nil {
		t.Fatal("want unknown-kind error")
	}
	if _, err := Run(Options{Kind: "cli", Name: "../x", Parent: dir}); err == nil {
		t.Fatal("want invalid-name error")
	}
	if err := os.MkdirAll(filepath.Join(dir, "full"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "full", "x"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(Options{Kind: "cli", Name: "full", Parent: dir}); err == nil {
		t.Fatal("want non-empty-dir error")
	}
}

func TestServiceTemplateHardening(t *testing.T) {
	dir := t.TempDir()
	rep, err := Run(Options{Kind: "service", Name: "demo", Parent: dir})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []struct{ file, needle string }{
		{"cmd/demo/main.go", "ReadTimeout"},
		{"cmd/demo/main.go", "WriteTimeout"},
		{"cmd/demo/main.go", "IdleTimeout"},
		{"cmd/demo/main.go", "MaxHeaderBytes"},
		{"cmd/demo/main.go", "SIGTERM"},
		{"cmd/demo/main.go", "BaseContext"},
		{"internal/server/server.go", "/readyz"},
		{"internal/server/server.go", "MaxBytesReader"},
		{"internal/server/server.go", "recover()"},
	} {
		b, readErr := os.ReadFile(filepath.Join(rep.Dir, want.file))
		if readErr != nil {
			t.Fatal(readErr)
		}
		if !strings.Contains(string(b), want.needle) {
			t.Errorf("%s must contain %q", want.file, want.needle)
		}
	}
}

func TestTemplateModuleAwareness(t *testing.T) {
	dir := t.TempDir()
	rep, err := Run(Options{Kind: "cli", Name: "demo", Parent: dir, Module: "github.com/benoitpetit/demo"})
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := os.ReadFile(filepath.Join(rep.Dir, ".golangci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cfg), "github.com/benoitpetit/demo") {
		t.Errorf("goimports local-prefixes must be the module path, got:\n%s", cfg)
	}
	app, err := os.ReadFile(filepath.Join(rep.Dir, "internal", "app", "app.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(app), "flag.NewFlagSet") {
		t.Errorf("the CLI template must show flag parsing, got:\n%s", app)
	}
}
