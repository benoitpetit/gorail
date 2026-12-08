package install

import (
	"os"
	"path/filepath"
	"strings"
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
	if err != nil || len(res) != 7 {
		t.Fatalf("want 7 agents, got %d: %v", len(res), err)
	}
	if res, _ := Run(Options{Targets: []string{"codex"}}); len(res) != 1 || res[0].Agent != "codex" {
		t.Fatalf("want codex only, got %+v", res)
	}
	proj := t.TempDir()
	if res, _ := Run(Options{Project: proj}); len(res) != 1 {
		t.Fatal("want one project result")
	} else if _, err := os.Stat(filepath.Join(proj, ".agents", "skills", "gorail", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
}

func TestInstallMultipleTargets(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	res, err := Run(Options{Targets: []string{"codex", "hermes"}})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, r := range res {
		got[r.Agent] = true
	}
	if len(res) != 2 || !got["codex"] || !got["hermes"] {
		t.Fatalf("want codex and hermes, got %+v", res)
	}
}

func TestInstallUnknownTarget(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	_, err := Run(Options{Targets: []string{"nope"}})
	if err == nil || !strings.Contains(err.Error(), "unknown agent") {
		t.Fatalf("want an unknown-agent error, got %v", err)
	}
}

func TestInstallAgentsList(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.MkdirAll(filepath.Join(home, ".hermes"), 0o755); err != nil {
		t.Fatal(err)
	}
	ags, err := Agents()
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, a := range ags {
		if a.Name == "hermes" {
			found["hermes"] = a.Detected
		}
		if a.Name == "claude" && a.Detected {
			t.Error("claude was not created and must not be detected")
		}
	}
	if ok, seen := found["hermes"]; !seen || !ok {
		t.Fatalf("hermes should be listed and detected, got %+v", found)
	}
}
