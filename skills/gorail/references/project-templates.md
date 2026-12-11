# What `gorail new` generates

`gorail new <kind> <name>` refuses a non-empty target directory and validates
the name (`^[A-Za-z][A-Za-z0-9_-]*$`). The module path defaults to the project
name; pass `--module` to set it.

Every kind also gets: `.golangci.yml`, `justfile`, `.gitignore`,
`.github/workflows/ci.yml` and `.gorail/project.json`.

## `cli`

```text
<name>/
  go.mod
  cmd/<name>/main.go          # signal context, call app.Run, set the exit code
  internal/app/app.go         # Run(ctx, args, w) error
  internal/app/app_test.go    # table tests against Run
  README.md
```

`main` does three things: build a context with `signal.NotifyContext`, call
`app.Run`, exit with its code. `Run` takes writers so tests capture output
without touching the real stdout. Use cobra if there are subcommands; otherwise
stdlib `flag`.

## `lib`

```text
<name>/
  go.mod
  <pkg>.go                    # public API
  <pkg>_test.go               # black-box tests
  README.md
```

Keep the public surface small; everything else goes under `internal/`. No
`panic` in the public API, no `init()` side effects, no CLI or config reading
inside a library.

## `service`

```text
<name>/
  go.mod
  cmd/<name>/main.go          # config, wiring, signal context, graceful shutdown
  internal/server/server.go   # routes and handlers
  internal/server/server_test.go
  README.md
```

`main` owns the process lifetime: start the server, wait on `ctx.Done()`, call
`server.Shutdown` with a timeout. The context listens to `SIGINT` and
`SIGTERM`: containers and service managers send `SIGTERM`. Handlers take `r.Context()`. Log with
`log/slog` (JSON handler). Keep `/healthz` cheap.

The generated server sets header, read, write and idle timeouts plus
`MaxHeaderBytes`; handlers are wrapped with a 1 MiB body limit and a panic
recoverer, and `/healthz` and `/readyz` are wired.

## `workspace`

```text
<name>/
  go.work                     # lists app and lib
  app/
    go.mod                    # requires lib with a local replace
    main.go
  lib/
    go.mod
    lib.go
    lib_test.go
  README.md
```

`go.work` is committed because this repo owns both modules. Each module has its
own `go.mod` so it can be released separately. Test with `GOWORK=off` before a
release to catch version mismatches. The generated CI loops over every `go.mod`
in the tree, so it passes at the workspace root instead of running `./...`
against the workspace root, where there is no module.

## Desktop GUI

For a new Go desktop GUI, prefer `github.com/egoist/mygo` (pure Go, no cgo;
native UI via `github.com/egoist/mygo/ui`, or a webview with typed Go IPC). It is
pre-1.0, so pin the version you tested. Scaffold with its CLI, then attach
gorail's lint and CI:

```bash
go run github.com/egoist/mygo/cmd/mygo@v0.11.1 init -template native <name>
cd <name> && gorail init --apply
```

Keep business logic in `internal/` packages decoupled from the UI so it stays
testable without a display server.

## After generation

```bash
gorail doctor --cwd <name>
gorail gate --cwd <name>
```

Fix blocking findings before writing feature code.
