// Package gate runs the verification gate: audit, gofmt, vet, lint, test, vuln, tidy.
package gate

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/benoitpetit/gorail/internal/audit"
)

// Status of a gate step or of the whole run.
type Status string

// Gate statuses. Missing tools are "degraded", never "pass".
const (
	Pass     Status = "pass"
	Fail     Status = "fail"
	Degraded Status = "degraded"
)

// Step is the outcome of one check.
type Step struct {
	Name       string `json:"name"`
	Command    string `json:"command,omitempty"`
	Status     Status `json:"status"`
	DurationMS int64  `json:"duration_ms"`
	TimedOut   bool   `json:"timed_out,omitempty"`
	Output     string `json:"output,omitempty"`
}

// Report is the full gate result.
type Report struct {
	CWD      string `json:"cwd"`
	Status   Status `json:"status"`
	ExitCode int    `json:"exit_code"`
	Error    string `json:"error,omitempty"`
	Steps    []Step `json:"gates"`
}

// Options control a run.
type Options struct {
	CWD           string
	Timeout       time.Duration
	Strict        bool // audit warnings also block
	AllowDegraded bool // degraded steps do not fail the run
}

// Run executes every gate in order.
func Run(opts Options) *Report {
	cwd, err := filepath.Abs(opts.CWD)
	rep := &Report{CWD: cwd, Steps: []Step{}}
	if err != nil {
		return failed(rep, "resolve cwd: "+err.Error())
	}
	if _, statErr := os.Stat(filepath.Join(cwd, "go.mod")); statErr != nil {
		return failed(rep, "no go.mod in "+cwd)
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Minute
	}

	rep.Steps = append(rep.Steps,
		auditStep(cwd, opts.Strict),
		fmtStep(cwd, timeout),
		importsStep(cwd, timeout),
		cmdStep("vet", cwd, timeout, "go", "vet", "./..."),
		cmdStep("build", cwd, timeout, "go", "build", "./..."),
		optionalStep("lint", "golangci-lint", cwd, timeout, "run", "./..."),
		testStep(cwd, timeout),
		optionalStep("vuln", "govulncheck", cwd, timeout, "./..."),
		tidyStep(cwd, timeout),
		cmdStep("verify", cwd, timeout, "go", "mod", "verify"),
	)

	rep.Status = Pass
	for _, s := range rep.Steps {
		switch s.Status {
		case Fail:
			rep.Status = Fail
		case Degraded:
			if rep.Status == Pass {
				rep.Status = Degraded
			}
		case Pass:
		}
	}
	if rep.Status == Fail || (rep.Status == Degraded && !opts.AllowDegraded) {
		rep.ExitCode = 2
	}
	return rep
}

func failed(rep *Report, msg string) *Report {
	rep.Status, rep.ExitCode, rep.Error = Fail, 2, msg
	return rep
}

func auditStep(cwd string, strict bool) Step {
	start := time.Now()
	s := Step{Name: "audit", Command: "gorail audit"}
	r, err := audit.Run(audit.Options{CWD: cwd, Strict: strict})
	s.DurationMS = time.Since(start).Milliseconds()
	switch {
	case err != nil:
		s.Status, s.Output = Fail, err.Error()
	case r.Blocking:
		s.Status = Fail
		s.Output = fmt.Sprintf("score %d/100: %d errors, %d warnings (run `gorail audit`)", r.Score, r.Errors, r.Warnings)
	default:
		s.Status = Pass
	}
	if len(r.ConfigWarnings) > 0 {
		s.Output = strings.Join(r.ConfigWarnings, "\n") + "\n" + s.Output
	}
	return s
}

func fmtStep(cwd string, timeout time.Duration) Step {
	return listStep(cmdStep("fmt", cwd, timeout, "gofmt", "-l", "."))
}

// importsStep checks import grouping; goimports is optional, so its absence
// degrades the gate like every other missing tool.
func importsStep(cwd string, timeout time.Duration) Step {
	return listStep(optionalStep("imports", "goimports", cwd, timeout, "-l", "."))
}

// listStep fails a passing step that printed unformatted files.
func listStep(s Step) Step {
	if s.Status == Pass && strings.TrimSpace(s.Output) != "" {
		s.Status = Fail
		s.Output = "unformatted files:\n" + s.Output
	}
	return s
}

func testStep(cwd string, timeout time.Duration) Step {
	args := []string{"test", "-count=1", "-shuffle=on"}
	race := raceAvailable()
	if race {
		args = append(args, "-race")
	}
	args = append(args, "./...")
	s := cmdStep("test", cwd, timeout, "go", args...)
	if !race && s.Status == Pass {
		s.Status = Degraded
		s.Output = "race detector unavailable (CGO_ENABLED != 1); tests ran without -race"
	}
	return s
}

func raceAvailable() bool {
	out, err := exec.CommandContext(context.Background(), "go", "env", "CGO_ENABLED").Output()
	return err == nil && strings.TrimSpace(string(out)) == "1"
}

// optionalStep runs bin, or reports "degraded" when it is not installed.
func optionalStep(name, bin, cwd string, timeout time.Duration, args ...string) Step {
	if _, err := exec.LookPath(bin); err != nil {
		return Step{Name: name, Command: bin, Status: Degraded, Output: bin + " not installed; this gate did not run"}
	}
	return cmdStep(name, cwd, timeout, bin, args...)
}

func cmdStep(name, cwd string, timeout time.Duration, bin string, args ...string) Step {
	s := Step{Name: name, Command: bin + " " + strings.Join(args, " ")}
	if _, err := exec.LookPath(bin); err != nil {
		s.Status, s.Output = Fail, bin+" not found on PATH"
		return s
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = cwd
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	start := time.Now()
	err := cmd.Run()
	s.DurationMS = time.Since(start).Milliseconds()
	out := strings.TrimSpace(buf.String())
	if len(out) > 2000 {
		out = "..." + out[len(out)-2000:]
	}
	s.Output = out
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		s.Status, s.TimedOut = Fail, true
		s.Output = fmt.Sprintf("timed out after %s", timeout)
	case err != nil:
		s.Status = Fail
	default:
		s.Status = Pass
	}
	return s
}

// tidyStep needs `go mod tidy -diff` (Go 1.23+). Detect the toolchain
// version instead of matching an error string: on older Go the check is
// skipped (degraded), on newer Go any failure is a real failure.
func tidyStep(cwd string, timeout time.Duration) Step {
	if !supportsTidyDiff(cwd) {
		return Step{Name: "tidy", Status: Degraded, Output: "go mod tidy -diff needs Go 1.23+; this gate did not run"}
	}
	return cmdStep("tidy", cwd, timeout, "go", "mod", "tidy", "-diff")
}

// supportsTidyDiff reports whether the go in PATH is at least 1.23.
func supportsTidyDiff(cwd string) bool {
	cmd := exec.CommandContext(context.Background(), "go", "env", "GOVERSION")
	cmd.Dir = cwd
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	return goMinorAtLeast(strings.TrimSpace(string(out)), 23)
}

// goMinorAtLeast parses the minor version from `go env GOVERSION`
// ("go1.23.4", "go1.24rc1") and reports whether it is >= minor.
func goMinorAtLeast(version string, minor int) bool {
	v := strings.TrimPrefix(version, "go")
	parts := strings.SplitN(v, ".", 2)
	if len(parts) != 2 {
		return false
	}
	i := 0
	for i < len(parts[1]) && parts[1][i] >= '0' && parts[1][i] <= '9' {
		i++
	}
	if i == 0 {
		return false
	}
	n, err := strconv.Atoi(parts[1][:i])
	return err == nil && n >= minor
}
