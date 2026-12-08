package clean

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCleanMeasuresOnly(t *testing.T) {
	cache := t.TempDir()
	if err := os.WriteFile(filepath.Join(cache, "blob"), make([]byte, 1<<20), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOCACHE", cache)
	rep, err := Run(Options{CWD: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Applied || rep.Before["GOCACHE"] < 1<<20 {
		t.Fatalf("want measured cache and no apply, got %+v", rep)
	}
}

func TestCleanApplyRunsGoClean(t *testing.T) {
	bin := t.TempDir()
	log := filepath.Join(bin, "calls.log")
	cache := t.TempDir()
	script := "#!/bin/sh\necho \"$@\" >> " + log + "\nif [ \"$1\" = env ]; then echo " + cache + "; fi\nexit 0\n"
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	rep, err := Run(Options{CWD: t.TempDir(), Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Commands) == 0 || !strings.Contains(rep.Commands[0], "clean -cache -testcache") {
		t.Fatalf("unexpected commands: %+v", rep.Commands)
	}
}

func TestCleanThresholdSkips(t *testing.T) {
	t.Setenv("GOCACHE", t.TempDir()) // cache vide
	rep, err := Run(Options{CWD: t.TempDir(), Apply: true, MinMB: 1024})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Commands) != 1 || rep.Commands[0] != "skipped: GOCACHE below threshold" {
		t.Fatalf("want skip, got %+v", rep.Commands)
	}
}
