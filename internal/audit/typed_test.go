package audit

import "testing"

func TestTypedMode(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "go.mod", "module x\n\ngo 1.24\n")
	write(t, dir, "lib.go", `package lib

import "sync"

type S struct{ mu sync.Mutex }

func doErrPair() (int, error) { return 0, nil }

func F(s S) {
	n, _ := doErrPair()
	_ = n
}
`)
	plain := rules(mustRun(t, Options{CWD: dir}))
	if plain["MUTEX_COPY"] != 0 || plain["BLANK_ERROR_DROP"] != 0 {
		t.Fatalf("AST mode should miss these, got %v", plain)
	}
	typed := rules(mustRun(t, Options{CWD: dir, Typed: true}))
	if typed["MUTEX_COPY"] != 1 || typed["BLANK_ERROR_DROP"] != 1 {
		t.Fatalf("typed mode must catch both, got %v", typed)
	}
}

func TestTypedModeDedupes(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "go.mod", "module x\n\ngo 1.24\n")
	write(t, dir, "lib.go", `package lib

import (
	"os"
	"sync"
)

func G(m sync.Mutex) {
	f, _ := os.Open("x")
	_ = f
}
`)
	typed := rules(mustRun(t, Options{CWD: dir, Typed: true}))
	if typed["MUTEX_COPY"] != 1 || typed["BLANK_ERROR_DROP"] != 1 {
		t.Fatalf("typed findings must not duplicate AST findings, got %v", typed)
	}
}

func TestTypedModeHonorsDocumentedDiscard(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "go.mod", "module x\n\ngo 1.24\n")
	write(t, dir, "lib.go", `package lib

import "fmt"

func F() {
	_, _ = fmt.Fprintf(nil, "x") //nolint:errcheck // CLI output write

	_, _ = fmt.Fprintf(nil, "y")
}
`)
	typed := rules(mustRun(t, Options{CWD: dir, Typed: true}))
	if typed["BLANK_ERROR_DROP"] != 1 {
		t.Fatalf("want only the undocumented discard, got %v", typed)
	}
}

func TestTypedModeReportsLoadErrors(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "go.mod", "module x\n\ngo 1.24\n")
	write(t, dir, "broken.go", "package lib\n\nfunc {\n")
	if _, err := Run(Options{CWD: dir, Typed: true}); err == nil {
		t.Fatal("a broken package must be reported in typed mode")
	}
}
