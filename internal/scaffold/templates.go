package scaffold

// Template sources for the generated blueprints. They are data: the output is
// part of the CLI contract: change them deliberately, with tests.

const libSrc = `// Package {{PKG}} is a Go library scaffolded by gorail.
package {{PKG}}

import (
	"errors"
	"fmt"
)

// ErrEmptyName is returned when Greet receives an empty name.
var ErrEmptyName = errors.New("empty name")

// Greet returns a greeting for name.
func Greet(name string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("greet: %w", ErrEmptyName)
	}
	return "hello, " + name, nil
}
`

const libTest = `package {{PKG}}

import (
	"errors"
	"testing"
)

func TestGreet(t *testing.T) {
	got, err := Greet("go")
	if err != nil || got != "hello, go" {
		t.Fatalf("Greet = %q, %v", got, err)
	}
	if _, err := Greet(""); !errors.Is(err, ErrEmptyName) {
		t.Fatalf("want ErrEmptyName, got %v", err)
	}
}
`

const cliMain = `// Command {{NAME}} is a CLI scaffolded by gorail.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"{{MODULE}}/internal/app"
)

func main() { os.Exit(run()) }

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := app.Run(ctx, os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	return 0
}
`

const cliApp = `// Package app holds the CLI logic so it stays testable.
package app

import (
	"context"
	"flag"
	"fmt"
	"io"
)

// Run executes the CLI with args and writes results to w.
func Run(ctx context.Context, args []string, w io.Writer) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("run: %w", err)
	}
	fs := flag.NewFlagSet("{{NAME}}", flag.ContinueOnError)
	fs.SetOutput(w)
	name := fs.String("name", "world", "who to greet")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}
	if _, err := fmt.Fprintf(w, "hello, %s\n", *name); err != nil {
		return fmt.Errorf("write output: %w", err)
	}
	return nil
}
`

const cliTest = `package app

import (
	"bytes"
	"context"
	"testing"
)

func TestRun(t *testing.T) {
	var buf bytes.Buffer
	if err := Run(context.Background(), []string{"--name", "go"}, &buf); err != nil {
		t.Fatal(err)
	}
	if buf.String() != "hello, go\n" {
		t.Fatalf("got %q", buf.String())
	}
}

func TestRunBadFlag(t *testing.T) {
	var buf bytes.Buffer
	if err := Run(context.Background(), []string{"--nope"}, &buf); err == nil {
		t.Fatal("want an error for an unknown flag")
	}
}
`

const serviceMain = `// Command {{NAME}} is an HTTP service scaffolded by gorail.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"{{MODULE}}/internal/server"
)

func main() { os.Exit(run()) }

func run() int {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           server.New(log),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
		// Requests inherit main's values but not its cancellation: Shutdown
		// drains in-flight requests, so SIGTERM must not abort them mid-flight.
		BaseContext: func(net.Listener) context.Context { return context.WithoutCancel(ctx) },
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Error("shutdown", "err", err)
		}
	}()
	log.Info("listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error("serve", "err", err)
		return 1
	}
	return 0
}
`

const serverSrc = `// Package server wires the HTTP handlers.
package server

import (
	"log/slog"
	"net/http"
)

// New returns the service handler.
func New(log *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte("ok")); err != nil {
			log.Error("write healthz", "err", err)
		}
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	return recoverer(log, limitBody(mux))
}

// limitBody caps request bodies so one client cannot exhaust memory.
func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		next.ServeHTTP(w, r)
	})
}

// recoverer turns a handler panic into a 500 instead of killing the process.
func recoverer(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Error("panic", "err", rec)
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
`

const serverTest = `package server

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthz(t *testing.T) {
	for _, path := range []string{"/healthz", "/readyz"} {
		rec := httptest.NewRecorder()
		// http.NewRequestWithContext works on every Go release; httptest.NewRequestWithContext needs Go 1.23+.
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, path, http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		New(slog.Default()).ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d", path, rec.Code)
		}
	}
}
`

const workspaceApp = `// Package main is the workspace entry point.
package main

import (
	"fmt"

	"{{MODULE}}/lib"
)

func main() { fmt.Println(lib.Greeting("workspace")) }
`
