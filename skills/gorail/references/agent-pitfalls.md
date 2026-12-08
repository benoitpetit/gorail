# Go mistakes agents make

The failure modes below appear in agent-written Go often enough to check every
one before a gate run. Entries marked **audit** are detected by
`gorail audit`; the rest are caught by `go vet`, the linters or review.

Each entry gives the failure, the rule, and a short before/after.

## 1. Dropped errors · audit

**Failure:** the error is thrown away to keep the code short.
**Rule:** handle it, return it wrapped with context, or document the discard.
If the API can change, return the error: a documented discard is the last
resort, not the first. `Close`, `Flush` and `Commit` errors count like any
other.

```go
// avoid
data, _ := json.Marshal(cfg)
os.WriteFile(path, data, 0o600)

// prefer
data, err := json.Marshal(cfg)
if err != nil {
	return fmt.Errorf("encode config: %w", err)
}
if err := os.WriteFile(path, data, 0o600); err != nil {
	return fmt.Errorf("write %s: %w", path, err)
}
```

## 2. `panic` in library code · audit

**Failure:** bad input from a caller crashes the whole process.
**Rule:** libraries return errors. Panic is for programmer errors only, never
for input.

```go
// avoid
func Parse(s string) Config {
	if s == "" {
		panic("empty config")
	}
	// ...
}

// prefer
var ErrEmpty = errors.New("empty config")

func Parse(s string) (Config, error) {
	if s == "" {
		return Config{}, ErrEmpty
	}
	// ...
}
```

## 3. `context.Background()` in a request path · audit

**Failure:** a handler starts work with a fresh context, so the client's
cancellation and deadline are lost.
**Rule:** pass the request context down. `Background()` belongs in `main`,
tests and background roots.

```go
// avoid
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.QueryContext(context.Background(), listSQL)
	// ...
}

// prefer
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.QueryContext(r.Context(), listSQL)
	// ...
}
```

## 4. Leaked goroutines · audit

**Failure:** a goroutine waits forever on a channel nobody closes or sends to.
**Rule:** every goroutine selects on a stop signal and has an owner that waits
for it.

```go
// avoid
go func() {
	for v := range jobs { // never ends if jobs is never closed
		process(v)
	}
}()

// prefer
go func() {
	for {
		select {
		case <-ctx.Done():
			return
		case v, ok := <-jobs:
			if !ok {
				return
			}
			process(v)
		}
	}
}()
```

## 5. `defer` inside a loop · audit

**Failure:** deferred calls pile up until the function returns; in a loop over
files that is every file descriptor held open at once.
**Rule:** put the loop body in a function, or close explicitly.

```go
// avoid
for _, p := range paths {
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	defer f.Close()
	process(f)
}

// prefer
for _, p := range paths {
	if err := processFile(p); err != nil {
		return err
	}
}

func processFile(p string) error {
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	defer f.Close()
	return process(f)
}
```

## 6. Copied `sync` values · audit

**Failure:** a value receiver or a plain assignment copies a mutex; the copy
locks nothing shared.
**Rule:** pointer receivers for types holding a lock. `go vet` (copylocks)
catches most of it.

```go
// avoid
func (c Counter) Inc() { c.mu.Lock(); defer c.mu.Unlock(); c.n++ }

// prefer
func (c *Counter) Inc() { c.mu.Lock(); defer c.mu.Unlock(); c.n++ }
```

## 7. `%v` instead of `%w` · audit

**Failure:** the cause becomes text and `errors.Is`/`errors.As` stop working.
**Rule:** `%w` when wrapping. `%v` only when you deliberately drop the cause.

```go
// avoid
return fmt.Errorf("load user: %v", err)

// prefer
return fmt.Errorf("load user %d: %w", id, err)
```

## 8. Side effects in `init()` · audit

**Failure:** importing a package opens connections or starts goroutines; tests
cannot control it.
**Rule:** `init()` registers values only. Wire dependencies in `main`.

```go
// avoid
var db *sql.DB

func init() { db = connect(os.Getenv("DATABASE_URL")) }

// prefer
func New(cfg Config) (*Store, error) {
	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	return &Store{db: db}, nil
}
```

## 9. Overusing `any` · audit

**Failure:** `map[string]interface{}` everywhere turns off the type checker and
pushes type assertions into callers.
**Rule:** concrete types first, generics when the logic repeats, `any` only at
real boundaries such as unknown JSON.

```go
// avoid
func Get(m map[string]interface{}, k string) interface{} { return m[k] }

// prefer
func Get[V any](m map[string]V, k string) (V, bool) {
	v, ok := m[k]
	return v, ok
}
```

## 10. Loop variable capture · audit

**Failure:** closures share one loop variable; every goroutine sees the last
value on Go older than 1.22.
**Rule:** check the `go` line in `go.mod`. On 1.22+ each iteration has its own
variable. If unsure, copy explicitly.

```go
for _, id := range ids {
	id := id
	go func() { fetch(id) }()
}
```

## 11. Writing to a nil map

**Failure:** `var m map[string]int` is nil; `m["x"]++` panics.
**Rule:** `make` it or use a literal.

```go
// avoid
var counts map[string]int
counts["x"]++

// prefer
counts := make(map[string]int)
counts["x"]++
```

## 12. `time.After` in a loop · audit

**Failure:** a new timer every iteration. Before Go 1.23 the timers are not reclaimed until they fire.
**Rule:** create one `time.Timer` outside the loop and `Reset` it; stop it when done.

```go
timer := time.NewTimer(5 * time.Second)
defer timer.Stop()
for {
	select {
	case msg := <-in:
		handle(msg)
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timer.Reset(5 * time.Second)
	case <-timer.C:
		return errTimeout
	}
}
```

## 13. Unbounded goroutines · audit · audit

**Failure:** one goroutine per item, no limit; ten thousand items means ten
thousand concurrent requests or file handles.
**Rule:** bound concurrency and stop on the first error.

```go
g, ctx := errgroup.WithContext(ctx)
g.SetLimit(8)
for _, j := range jobs {
	g.Go(func() error { return handle(ctx, j) })
}
if err := g.Wait(); err != nil {
	return err
}
```

`errgroup` is `golang.org/x/sync/errgroup`.

## 14. `log.Fatal` / `os.Exit` in library code · audit

**Failure:** a helper exits the process: defers do not run, the caller cannot
report the error and tests die with it.
**Rule:** only `main` ends the process. Everything else returns the error.

```go
// avoid
func Load(path string) Config {
	cfg, err := read(path)
	if err != nil {
		log.Fatal(err)
	}
	return cfg
}

// prefer
func Load(path string) (Config, error) {
	cfg, err := read(path)
	if err != nil {
		return Config{}, fmt.Errorf("load %s: %w", path, err)
	}
	return cfg, nil
}
```

## 15. Response body leaked on an early return

**Failure:** `defer resp.Body.Close()` comes after a status check, so the
non-200 path returns without closing the body and leaks the connection.
**Rule:** close the body immediately after the transport error check, before
any early return.

```go
// avoid: the status check returns before the defer
resp, err := http.Get(url)
if err != nil {
	return nil, err
}
if resp.StatusCode != http.StatusOK {
	return nil, fmt.Errorf("status %s", resp.Status)
}
defer resp.Body.Close()

// prefer
resp, err := http.Get(url)
if err != nil {
	return nil, err
}
defer resp.Body.Close()
if resp.StatusCode != http.StatusOK {
	return nil, fmt.Errorf("status %s", resp.Status)
}
```

## 16. A new client per request

**Failure:** `&http.Client{}` or `sql.Open` inside a handler drops connection
pooling and can exhaust sockets and file descriptors.
**Rule:** one long-lived client per process, created in `main` and passed
down; set timeouts and a transport with sane limits.

```go
// avoid
func fetch(url string) (*http.Response, error) {
	return (&http.Client{Timeout: 5 * time.Second}).Get(url)
}

// prefer: one client in main
var client = &http.Client{Timeout: 5 * time.Second}

func fetch(url string) (*http.Response, error) {
	return client.Get(url)
}
```
