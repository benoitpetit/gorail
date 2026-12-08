package doctor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func isolateCaches(t *testing.T) {
	t.Helper()
	t.Setenv("GOCACHE", t.TempDir())
	t.Setenv("GOMODCACHE", t.TempDir())
}

func TestDoctorToolInstallHints(t *testing.T) {
	for _, tool := range toolList {
		if !tool.Required && tool.InstallHint == "" {
			t.Errorf("optional tool %q has no installation hint", tool.Name)
		}
	}
}

func TestDoctorAirInstallCommand(t *testing.T) {
	for _, tool := range toolList {
		if tool.Name != "air" {
			continue
		}
		if !strings.HasPrefix(tool.InstallHint, "go install github.com/air-verse/air@") {
			t.Fatalf("air hint should be a go install command, got %q", tool.InstallHint)
		}
		return
	}
	t.Fatal("air is not listed")
}

func TestDoctorInstallHintJSON(t *testing.T) {
	withHint, err := json.Marshal(Tool{Name: "gotestsum", InstallHint: "go install gotest.tools/gotestsum@latest"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(withHint), `"install_hint":"go install gotest.tools/gotestsum@latest"`) {
		t.Fatalf("JSON is missing install_hint: %s", withHint)
	}

	withoutHint, err := json.Marshal(Tool{Name: "go"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(withoutHint), "install_hint") {
		t.Fatalf("empty install_hint should be omitted: %s", withoutHint)
	}
}

func TestDoctorOmitsHintForFoundTool(t *testing.T) {
	isolateCaches(t)
	bin := t.TempDir()
	for _, name := range []string{"go", "staticcheck"} {
		path := filepath.Join(bin, name)
		if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)

	rep := Run(t.TempDir())
	for _, tool := range rep.Tools {
		if tool.Name == "staticcheck" {
			if !tool.Found {
				t.Fatal("stub staticcheck should be found")
			}
			if tool.InstallHint != "" {
				t.Fatalf("found tool should not carry installation guidance: %+v", tool)
			}
			return
		}
	}
	t.Fatal("staticcheck is not listed")
}

func TestDoctorProjectAndIssues(t *testing.T) {
	isolateCaches(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rep := Run(dir)
	if !rep.Project["go.mod"] || rep.Project[".golangci.yml"] {
		t.Fatalf("unexpected project map: %+v", rep.Project)
	}
	var noLint bool
	for _, i := range rep.Issues {
		if i.Code == "NO_GOLANGCI_CONFIG" && !i.Blocking {
			noLint = true
		}
	}
	if !noLint {
		t.Fatalf("want a non-blocking NO_GOLANGCI_CONFIG, got %+v", rep.Issues)
	}
}

func TestDoctorVendorConflict(t *testing.T) {
	isolateCaches(t)
	t.Setenv("GOFLAGS", "-mod=vendor")
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rep := Run(dir)
	if rep.ExitCode != 2 {
		t.Fatalf("want blocking vendor conflict, got %+v", rep.Issues)
	}
}

func TestDoctorNoGoMod(t *testing.T) {
	isolateCaches(t)
	rep := Run(t.TempDir())
	if len(rep.Issues) == 0 || rep.ExitCode != 0 {
		t.Fatalf("NO_GO_MOD is non-blocking, got exit %d: %+v", rep.ExitCode, rep.Issues)
	}
}

func TestVersionLess(t *testing.T) {
	cases := []struct {
		have, want string
		less       bool
	}{
		{"go1.21.0", "1.22", true},
		{"go1.22.1", "1.22", false},
		{"go1.23", "1.22", false},
	}
	for _, c := range cases {
		if got := versionLess(c.have, c.want); got != c.less {
			t.Errorf("versionLess(%q, %q) = %v, want %v", c.have, c.want, got, c.less)
		}
	}
}

func TestDoctorRaceWithoutCGO(t *testing.T) {
	isolateCaches(t)
	t.Setenv("GOFLAGS", "-race")
	t.Setenv("CGO_ENABLED", "0")
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rep := Run(dir)
	if rep.ExitCode != 2 {
		t.Fatalf("want a blocking race/cgo conflict, got %+v", rep.Issues)
	}
	found := false
	for _, i := range rep.Issues {
		if i.Code == "RACE_WITHOUT_CGO" && i.Blocking {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing RACE_WITHOUT_CGO: %+v", rep.Issues)
	}
}

func TestDoctorToolchainTooOld(t *testing.T) {
	isolateCaches(t)
	t.Setenv("GOTOOLCHAIN", "local")
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n\ngo 99.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rep := Run(dir)
	found := false
	for _, i := range rep.Issues {
		if i.Code == "TOOLCHAIN_TOO_OLD" && i.Blocking {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing TOOLCHAIN_TOO_OLD: %+v", rep.Issues)
	}
}
