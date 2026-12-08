# Resources and performance

Make it correct first, then measure, then optimize only what the measurement
names. Most "slow Go" is excess work (allocations, I/O, queries), not the
compiler.

## Measure first

```bash
go test -run '^$' -bench . -benchmem ./...     # ns/op, B/op, allocs/op
go test -cpuprofile cpu.out -memprofile mem.out -bench . ./pkg
go tool pprof -top cpu.out                     # then: pprof -http=:8081 cpu.out
go tool trace trace.out                       # goroutine scheduling, blocking
```

- Write a benchmark with `b.ReportAllocs()` before touching a hot path.
- Compare with `benchstat old.txt new.txt`; a single run is noise.
- A profile names the function to fix. Rewriting code because it "looks slow"
  is how code gets more complex and no faster.

## Allocations

- Preallocate when the size is known: `make([]T, 0, n)`, `make(map[K]V, n)`.
- Build strings with `strings.Builder` (or `bytes.Buffer`), never `+=` in a loop.
- Avoid `fmt.Sprintf` in hot paths: it allocates and parses a format.
  `strconv.Itoa`, `errors.Join`, or plain concatenation are cheaper.
- Convert once: `[]byte(s)` copies. Keep the `[]byte` and use
  `bytes.HasPrefix` instead of round-tripping.
- Reuse a buffer across calls when the API allows it; `sync.Pool` only when a
  profile shows the allocation matters (it makes ownership harder).
- Pass large structs by pointer, small ones by value. Measure before deciding.

## I/O and files

- Wrap files and sockets in `bufio.Reader`/`bufio.Writer`; a `Write` per line is
  a syscall per line. Always `Flush()` (and check the error) before returning.
- Stream instead of loading: `io.Copy`, `io.CopyN`, `json.Decoder` on the
  reader. `io.ReadAll` on an unbounded input is a memory exhaustion bug.
- Bound every external input: `http.MaxBytesReader`, `io.LimitReader`,
  `bufio.Scanner.Buffer(max, max)`.
- One `os.File` per use, closed on every path (see the defer rules).

## Network and databases

- One long-lived `http.Client` and `sql.DB` per process, created in `main`.
  A client per request drops connection reuse and exhausts sockets.
- Always set timeouts: client `Timeout`, transport dial/TLS/header timeouts,
  server read/write/idle timeouts.
- Set pool limits on `sql.DB` (`SetMaxOpenConns`, `SetMaxIdleConns`,
  `SetConnMaxLifetime`) to match the database, not the number of goroutines.
- Context on every query and request (`QueryContext`, `ExecContext`,
  `NewRequestWithContext`).
- Fix the query, not the loop: an N+1 becomes one join or one `IN` query;
  add the index the `EXPLAIN` names; batch inserts in a transaction.
- Reuse prepared statements and `bytes.Buffer` encoders where it shows up.

## Concurrency

- Bound the fan-out (`errgroup.SetLimit`, a semaphore, a worker pool) and stop
  on the first error. Unbounded goroutines are a resource leak with extra steps.
- Backpressure is a feature: an unbuffered or small queue keeps memory flat.
- Shrink the critical section: do I/O outside the lock. Split hot counters into
  sharded counters or `atomic` when the profile shows contention.
- Prefer `errgroup` over hand-rolled `WaitGroup` + error channel.

## Memory

- A small subslice keeps the whole backing array alive: use `slices.Clone` or
  `strings.Clone` before storing a fragment long-term.
- Bound caches: size limit plus TTL or eviction. An unbounded map is a leak.
- Services: set `GOMEMLIMIT`/`debug.SetMemoryLimit` near the container limit and
  check `runtime/metrics` or pprof heap in production, not `runtime.ReadMemStats`
  on a hot path.
- Goroutine leaks show in `pprof goroutine`; a stack that never moves is a leak.

## Before calling it optimized

- A benchmark (old vs new) or a profile justifies each change.
- Tests still pass with `-race`, and the behavior is identical.
- The simpler code wins when the numbers are equal.
