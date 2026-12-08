// Package clean measures and compacts the Go build cache.
package clean

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/benoitpetit/gorail/internal/doctor"
)

// Report is the clean result.
type Report struct {
	Applied     bool             `json:"applied"`
	Before      map[string]int64 `json:"before_bytes"`
	After       map[string]int64 `json:"after_bytes,omitempty"`
	Freed       int64            `json:"freed_bytes,omitempty"`
	Commands    []string         `json:"commands"`
	ThresholdMB int64            `json:"threshold_mb"`
}

// Options control a run.
type Options struct {
	CWD      string
	Apply    bool
	ModCache bool  // also drop the module cache (re-download needed)
	MinMB    int64 // only clean when GOCACHE exceeds this many MiB
}

func goEnv(key string) string {
	out, err := exec.CommandContext(context.Background(), "go", "env", key).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func measure() map[string]int64 {
	m := map[string]int64{}
	for _, k := range []string{"GOCACHE", "GOMODCACHE"} {
		if dir := goEnv(k); dir != "" {
			m[k] = doctor.DirSize(dir)
		}
	}
	return m
}

// Run reports cache sizes and, with Apply, runs `go clean`.
func Run(opts Options) (*Report, error) {
	r := &Report{Applied: opts.Apply, Before: measure(), Commands: []string{}, ThresholdMB: opts.MinMB}
	args := []string{"clean", "-cache", "-testcache"}
	if opts.ModCache {
		args = append(args, "-modcache")
	}
	r.Commands = append(r.Commands, "go "+strings.Join(args, " "))
	if !opts.Apply {
		return r, nil
	}
	if r.Before["GOCACHE"] < opts.MinMB*1024*1024 {
		r.Commands = []string{"skipped: GOCACHE below threshold"}
		return r, nil
	}
	cmd := exec.CommandContext(context.Background(), "go", args...)
	cmd.Dir = opts.CWD
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("go clean: %w: %s", err, strings.TrimSpace(string(out)))
	}
	r.After = measure()
	for k, b := range r.Before {
		r.Freed += b - r.After[k]
	}
	return r, nil
}
