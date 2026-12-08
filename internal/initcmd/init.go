// Package initcmd adds gorail lint, CI and task-runner config to an existing Go project.
package initcmd

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/benoitpetit/gorail/skills"
)

// Action is one planned or applied file operation.
type Action struct {
	Path   string `json:"path"`
	Op     string `json:"op"` // create | skip-exists | overwrite
	Reason string `json:"reason,omitempty"`
}

// Report is the init result.
type Report struct {
	CWD     string   `json:"cwd"`
	Applied bool     `json:"applied"`
	Actions []Action `json:"actions"`
}

// Options control a run.
type Options struct {
	CWD   string
	Apply bool
	Force bool
	CI    string // "github" or ""
}

const projectJSON = "{\n  \"version\": 1,\n  \"waivers\": []\n}\n"

type target struct{ src, dst string }

// Run plans (and, with Apply, performs) the file operations. It is idempotent.
func Run(opts Options) (*Report, error) {
	cwd, err := filepath.Abs(opts.CWD)
	if err != nil {
		return nil, fmt.Errorf("resolve cwd: %w", err)
	}
	if _, statErr := os.Stat(filepath.Join(cwd, "go.mod")); statErr != nil {
		return nil, fmt.Errorf("no go.mod in %s; run `gorail new` or `go mod init` first", cwd)
	}
	targets := []target{
		{"assets/golangci.yml", ".golangci.yml"},
		{"assets/justfile", "justfile"},
		{"assets/gitignore", ".gitignore"},
	}
	switch opts.CI {
	case "":
	case "github":
		targets = append(targets, target{"assets/ci.yml", ".github/workflows/ci.yml"})
	default:
		return nil, fmt.Errorf("unknown --ci %q (supported: github)", opts.CI)
	}

	rep := &Report{CWD: cwd, Applied: opts.Apply, Actions: []Action{}}
	mod := modulePath(cwd)
	for _, t := range targets {
		data, readErr := fs.ReadFile(skills.FS, skills.Root+"/"+t.src)
		if readErr != nil {
			return nil, fmt.Errorf("embedded asset %s: %w", t.src, readErr)
		}
		data = []byte(strings.ReplaceAll(string(data), "{{MODULE}}", mod))
		a := plan(cwd, t.dst, opts.Force)
		rep.Actions = append(rep.Actions, a)
		if opts.Apply && a.Op != "skip-exists" {
			if err := write(filepath.Join(cwd, filepath.FromSlash(t.dst)), data); err != nil {
				return nil, err
			}
		}
	}
	a := plan(cwd, ".gorail/project.json", opts.Force)
	rep.Actions = append(rep.Actions, a)
	if opts.Apply && a.Op != "skip-exists" {
		if err := write(filepath.Join(cwd, ".gorail", "project.json"), []byte(projectJSON)); err != nil {
			return nil, err
		}
	}
	return rep, nil
}

// modulePath returns the module directive of cwd/go.mod. A malformed go.mod
// falls back to the directory name so the generated config stays valid.
func modulePath(cwd string) string {
	data, err := os.ReadFile(filepath.Join(cwd, "go.mod"))
	if err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			if f := strings.Fields(line); len(f) == 2 && f[0] == "module" {
				return f[1]
			}
		}
	}
	return filepath.Base(cwd)
}

func plan(cwd, rel string, force bool) Action {
	if _, err := os.Stat(filepath.Join(cwd, filepath.FromSlash(rel))); err == nil {
		if force {
			return Action{Path: rel, Op: "overwrite"}
		}
		return Action{Path: rel, Op: "skip-exists", Reason: "already present (use --force to overwrite)"}
	}
	return Action{Path: rel, Op: "create"}
}

func write(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

// WriteFile is exported for the scaffold package.
func WriteFile(path string, data []byte) error { return write(path, data) }
