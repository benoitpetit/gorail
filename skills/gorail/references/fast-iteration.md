# Fast iteration and testing

Most time in the edit → compile → test loop goes to running too much, not to
compiling. Shorten the loop before optimizing anything else.

## Tools

| Tool | Use for | Notes |
|---|---|---|
| `go test` flags | The default loop | Built in |
| `air` (`github.com/air-verse/air`) | Rebuild and restart a service on save | `air init` writes the config |
| `gow` (`github.com/mitranim/gow`) | Re-run any `go` command on change | Lighter than air for CLIs and tests |
| `gotestsum` (`gotest.tools/gotestsum`) | Readable output, JUnit XML | Wraps `go test`, same flags |
| `go work` | Multi-module development | See below |
| `dlv` (Delve) | Debugging | Build with `-gcflags='all=-N -l'` |

## `go test` flags

```bash
go test -run '^TestParse$/empty_input' ./internal/parse  # one case
go test -short ./...                                      # skip slow tests
go test -count=1 ./...                                    # bypass the result cache
go test -shuffle=on ./...                                 # random order, prints the seed
go test -shuffle=1234567 ./...                            # replay a failing order
go test -race -failfast ./...                             # race detector, stop early
go test -run '^$' -bench . -benchmem ./...                # benchmarks only
go test -fuzz=FuzzParse -fuzztime=30s ./internal/parse    # fuzzing
```

Rules: anchor `-run` regexes (`^TestName$`); use `-count=1` when a result looks
suspicious and always in CI (the cache does not know about env vars or files a
test reads); mark slow tests with `testing.Short()`; use `t.Parallel()` only for
tests that share no mutable globals (`t.Setenv` disables it).

## Watchers

```bash
air init && air            # service: rebuild and restart on save
gow -c test -short ./...    # tests: rerun on save
```

Add `tmp/` to `.gitignore` for air's build output.

## Reading test output

```bash
gotestsum --format pkgname -- -short ./...
gotestsum --junitfile report.xml -- -count=1 -race ./...
```

Plain `go test` is enough locally; use `gotestsum` in CI when you need a JUnit
report.

## Mutation testing

Coverage says a line ran; mutation testing says a test would notice if it were
wrong. `gremlins` flips operators and conditions, reruns the suite for each
mutant and reports the ones that survived: a surviving mutant is an assertion
hole.

```bash
just mutate ./internal/parse        # or: gremlins unleash ./internal/parse
gremlins unleash --dry-run ./...    # list mutants without running tests
```

It is slow because the suite runs once per covered mutant. Run it on one
package at a time, on demand, never in the inner loop. Use
`--threshold-efficacy` to turn the score into a gate.

## Debugging a build

Optimizations hide the code you are stepping through. Turn them off only for the
package under debug:

```bash
go build -gcflags='all=-N -l' -o ./tmp/app ./cmd/app
dlv exec ./tmp/app
```

`all=` unoptimizes every package; prefer
`-gcflags='github.com/you/mod/internal/parse=-N -l'` for one.

## Multi-module work

```bash
go work init ./apps/api ./libs/core
go work use ./apps/api ./libs/core
go test ./...
```

Commit `go.work` only in a workspace repo that owns all its modules; keep it out
of a library repo because it hides version mismatches. Before a release, check
published-module behavior with `GOWORK=off go test ./...`.
