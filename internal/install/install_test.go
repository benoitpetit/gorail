package install

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstallDetectedTargets(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, d := range []string{".claude", ".config/opencode"} {
		if err := os.MkdirAll(filepath.Join(home, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	res, err := Run(Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 2 {
		t.Fatalf("want 2 detected agents, got %+v", res)
	}
	for _, r := range res {
		if _, err := os.Stat(filepath.Join(r.Path, "SKILL.md")); err != nil {
			t.Errorf("%s: %v", r.Agent, err)
		}
	}
}

func TestInstallAllTargetAndProject(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	res, err := Run(Options{All: true})
	if err != nil || len(res) != 6 {
		t.Fatalf("want 6 agents, got %d: %v", len(res), err)
	}
	if res, _ := Run(Options{Target: "codex"}); len(res) != 1 || res[0].Agent != "codex" {
		t.Fatalf("want codex only, got %+v", res)
	}
	proj := t.TempDir()
	if res, _ := Run(Options{Project: proj}); len(res) != 1 {
		t.Fatal("want one project result")
	} else if _, err := os.Stat(filepath.Join(proj, ".agents", "skills", "gorail", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
}
