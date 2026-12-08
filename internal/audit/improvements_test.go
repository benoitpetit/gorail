package audit

import "testing"

func severityByRule(r *Report) map[string]Severity {
	m := map[string]Severity{}
	for _, f := range r.Findings {
		m[f.Rule] = f.Severity
	}
	return m
}

func TestInvariantRulesAreErrors(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "lib.go", `package lib

import (
	"context"
	"fmt"
	"os"
	"time"
)

func F(ctx context.Context) error {
	f, _ := os.Open("x")
	_ = f
	_ = context.Background()
	go func() {
		for {
			select {
			case <-time.After(time.Second):
			}
		}
	}()
	err := fmt.Errorf("x")
	return fmt.Errorf("wrap: %v", err)
}
`)
	sev := severityByRule(mustRun(t, Options{CWD: dir}))
	for _, r := range []string{"BLANK_ERROR_DROP", "CTX_BACKGROUND", "ERRORF_NO_WRAP", "GOROUTINE_NO_STOP"} {
		if sev[r] != SevError {
			t.Errorf("%s severity = %q, want error", r, sev[r])
		}
	}
}

func TestDiscardNeedsReason(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "lib.go", `package lib

import "os"

func F() {
	f, _ := os.Open("x") // TODO
	_ = f
	g, _ := os.Open("y") //nolint:errcheck // optional config file
	_ = g
}
`)
	if got := rules(mustRun(t, Options{CWD: dir})); got["BLANK_ERROR_DROP"] != 1 {
		t.Fatalf("want only the TODO discard flagged, got %v", got)
	}
}

func TestContextBackgroundInHTTPHandler(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "lib.go", `package lib

import (
	"context"
	"net/http"
)

func H(w http.ResponseWriter, r *http.Request) {
	_ = context.Background()
}
`)
	if got := rules(mustRun(t, Options{CWD: dir})); got["CTX_BACKGROUND"] != 1 {
		t.Fatalf("want CTX_BACKGROUND in a handler, got %v", got)
	}
}

func TestInitBodyInspection(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "a.go", `package lib

import "flag"

func init() { flag.String("x", "", "x") }
`)
	write(t, dir, "b.go", `package lib

var db int

func connect() int { return 1 }

func init() { db = connect() }
`)
	if got := rules(mustRun(t, Options{CWD: dir})); got["INIT_SIDE_EFFECT"] != 1 {
		t.Fatalf("want only the connect() init flagged, got %v", got)
	}
}

func TestGoroutineSelectWithoutDone(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "lib.go", `package lib

func F(jobs <-chan int) {
	go func() {
		for {
			select {
			case v := <-jobs:
				_ = v
			}
		}
	}()
}
`)
	if got := rules(mustRun(t, Options{CWD: dir})); got["GOROUTINE_NO_STOP"] != 1 {
		t.Fatalf("want GOROUTINE_NO_STOP for a select without a done path, got %v", got)
	}
}

func TestMutexCopyInResult(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "lib.go", `package lib

import "sync"

func New() sync.Mutex { return sync.Mutex{} }
`)
	if got := rules(mustRun(t, Options{CWD: dir})); got["MUTEX_COPY"] != 1 {
		t.Fatalf("want MUTEX_COPY for a sync value result, got %v", got)
	}
}

func TestTimeTickAndTickerInLoop(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "lib.go", `package lib

import "time"

func F(ch <-chan int) {
	for range ch {
		<-time.Tick(time.Second)
		t := time.NewTicker(time.Second)
		_ = t
	}
}
`)
	if got := rules(mustRun(t, Options{CWD: dir})); got["TIME_AFTER_IN_LOOP"] != 2 {
		t.Fatalf("want Tick and unstopped Ticker flagged, got %v", got)
	}
}

func TestWorkspaceGoModsAudited(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "go.work", "go 1.22\n\nuse (\n\t./app\n)\n")
	write(t, dir, "app/go.mod", "module x/app\n\ngo 1.21\n\nreplace x/lib => ../lib\n")
	write(t, dir, "app/main.go", `package main

func F(xs []int) {
	for _, v := range xs {
		go func() { _ = v }()
	}
}
`)
	got := rules(mustRun(t, Options{CWD: dir}))
	if got["LOOPVAR_CAPTURE"] != 1 {
		t.Fatalf("want the nested module's go version applied, got %v", got)
	}
	if got["REPLACE_DIRECTIVE"] != 0 {
		t.Fatalf("a workspace-relative replace is not a finding, got %v", got)
	}
	write(t, dir, "app/go.mod", "module x/app\n\ngo 1.21\n\nreplace x/lib => example.com/lib v1.0.0\n")
	got = rules(mustRun(t, Options{CWD: dir}))
	if got["REPLACE_DIRECTIVE"] != 1 {
		t.Fatalf("want REPLACE_DIRECTIVE for a module replace, got %v", got)
	}
}

func TestAnyDensityOnlyInStyle(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "many.go", `package lib

var A any
var B any
var C any
var D any
var E any
var F any
var G any
var H any
var I any
`)
	if got := rules(mustRun(t, Options{CWD: dir})); got["ANY_DENSITY"] != 0 {
		t.Fatalf("ANY_DENSITY must be off by default, got %v", got)
	}
	if got := rules(mustRun(t, Options{CWD: dir, Style: true})); got["ANY_DENSITY"] != 1 {
		t.Fatalf("ANY_DENSITY must fire with Style, got %v", got)
	}
}

func TestRuleSeverityOverride(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "lib.go", `package lib

import "fmt"

func F() { fmt.Println("x") }
`)
	write(t, dir, ".gorail/project.json", `{"rules":{"PRINT_IN_LIB":"error"}}`)
	if sev := severityByRule(mustRun(t, Options{CWD: dir})); sev["PRINT_IN_LIB"] != SevError {
		t.Fatalf("override to error not applied, got %v", sev)
	}
	write(t, dir, ".gorail/project.json", `{"rules":{"PRINT_IN_LIB":"off"}}`)
	if got := rules(mustRun(t, Options{CWD: dir})); got["PRINT_IN_LIB"] != 0 {
		t.Fatalf("override to off not applied, got %v", got)
	}
}

func TestSARIF(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "lib.go", `package lib

func F() { panic("x") }
`)
	rep := mustRun(t, Options{CWD: dir})
	doc := ToSARIF(rep)
	if doc["version"] != "2.1.0" {
		t.Fatalf("want SARIF 2.1.0, got %v", doc["version"])
	}
	runs, ok := doc["runs"].([]any)
	if !ok || len(runs) != 1 {
		t.Fatalf("want one run, got %v", doc["runs"])
	}
	runMap, ok := runs[0].(map[string]any)
	if !ok {
		t.Fatalf("run is not an object: %v", runs[0])
	}
	results, ok := runMap["results"].([]any)
	if !ok {
		t.Fatalf("results is not a list: %v", runMap["results"])
	}
	if len(results) != len(rep.Findings) {
		t.Fatalf("want %d results, got %d", len(rep.Findings), len(results))
	}
	first, ok := results[0].(map[string]any)
	if !ok {
		t.Fatalf("result is not an object: %v", results[0])
	}
	if first["ruleId"] != "PROD_PANIC" || first["level"] != "error" {
		t.Fatalf("unexpected first result: %v", first)
	}
}
