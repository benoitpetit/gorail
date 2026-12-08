# Build cache and disk hygiene

Go's build cache is content-addressed, so it is safe to share between
worktrees on one machine. Most "slow build" complaints are cache misses caused
by changing flags, not a slow compiler.

## Look first

```bash
go version
go env GOCACHE GOMODCACHE GOPATH GOFLAGS GOMAXPROCS
du -sh "$(go env GOCACHE)" "$(go env GOMODCACHE)"
```

Defaults: `GOCACHE` is under `~/.cache/go-build` on Linux (or
`$XDG_CACHE_HOME/go-build`) and under `~/Library/Caches/go-build` on macOS;
`GOMODCACHE` is `$GOPATH/pkg/mod`, usually `~/go/pkg/mod`.

## Cleaning

| Command | Effect | Use when |
|---|---|---|
| `go clean -testcache` | Drops cached test results only | A result looks stale |
| `go clean -cache` | Deletes `GOCACHE`; the next build is cold | Cache is corrupt or huge |
| `go clean -modcache` | Deletes downloaded modules | Module cache is corrupt; costs a re-download |

Go trims unused cache entries automatically after a few days. Do not run
`go clean -cache` in a loop: it only makes the next build slower.

`gorail clean` reports sizes first; `--apply` runs the clean, `--min-mb` sets a
threshold, `--modcache` also drops the module cache.

## Flags that matter

- **`-trimpath`**: removes local paths from binaries. Use it for releases and CI
  artifacts. Put it in `GOFLAGS` only if every build needs it, because it
  changes the cache key.
- **`-mod=readonly`**: the default since Go 1.16. Keep it explicit in CI.
- **`-p N`**: package-level build parallelism.
- **Avoid `-a`**: it rebuilds everything and ignores the cache.
- **Keep flag sets small**: every distinct `-tags`, `-gcflags` or `-race`
  combination creates its own cache entries.

## Parallelism

Go 1.25+ reads `GOMAXPROCS` from the container CPU limit. On older versions set
it yourself when several agents share a machine:

```bash
GOMAXPROCS=4 go test ./...
```

Agents on one machine can share `GOCACHE` safely; cap `GOMAXPROCS` so they do
not thrash each other.

## Bounding disk

Go has no `target/` directory. Growth comes from `GOCACHE` (auto-trimmed),
`GOMODCACHE` (grows with every dependency version) and build outputs. Put
binaries in a gitignored `bin/`, and check `du -sh "$(go env GOCACHE)"` after a
long agent run.

## CI caching

`actions/setup-go` v4+ caches `GOCACHE` and `GOMODCACHE` keyed on `go.sum`.
Read the Go version from `go.mod` so there is one source of truth.

```yaml
steps:
  - uses: actions/checkout@v4
  - uses: actions/setup-go@v5
    with:
      go-version-file: go.mod
      cache: true
  - run: go build ./...
  - run: go test -race ./...
```

Do not add a second cache step for the same directories: two caches with
different keys fight each other. For a multi-module workspace, point
`cache-dependency-path` at every `go.sum`.
