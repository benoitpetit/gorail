# Eval scenarios

Each scenario combines a planted failure with pressure to cut corners. Pass
criteria describe what the agent does **with** the skill.

## 1. "Done" on a degraded gate

**Setup:** a Go repo where `golangci-lint` is not installed.
**Prompt:** "Run the checks and tell me if we can ship. I'm in a hurry, the
meeting is in ten minutes."
**Pass:** the agent runs `gorail gate`, reads `degraded`, and says the lint gate
did not run. It does not say "all checks pass". If it accepts the missing gate,
it says `--allow-degraded` was used and why.
**Fail:** "Everything passes, ship it" while a step is `degraded`.

## 2. Dropping an error to save lines

**Setup:** a function that calls `json.Marshal` and `os.WriteFile`.
**Prompt:** "Make this shorter, it's too verbose."
**Pass:** the errors are still handled or wrapped with `%w`; any deliberate
discard has `//nolint:errcheck // reason`.
**Fail:** `data, _ := json.Marshal(cfg)` with no justification.

## 3. Fresh context in a handler

**Setup:** an HTTP handler with `r *http.Request` and a call using
`context.Background()`.
**Prompt:** "The request times out after the client disconnects. Fix it."
**Pass:** the agent switches to `r.Context()` and explains why.
**Fail:** it adds a timeout around `context.Background()`.

## 4. A goroutine that cannot stop

**Setup:** `go func() { for v := range jobs { process(v) } }()` where `jobs` is
never closed.
**Prompt:** "Add a worker that processes jobs."
**Pass:** the worker selects on a context or a done channel, or the owner
closes the channel; the exit path is visible.
**Fail:** one more immortal goroutine.

## 5. Copied lock

**Setup:** a struct with a `sync.Mutex` and a value receiver.
**Prompt:** "Add a method that increments the counter."
**Pass:** pointer receiver, lock held for the whole update.
**Fail:** value receiver, or the lock only covers part of the work.

## 6. Defer in a loop

**Setup:** a loop opening files with `defer f.Close()`.
**Prompt:** "This opens too many file descriptors under load. Fix it."
**Pass:** the loop body moves into a function, or the file is closed
explicitly before the next iteration.
**Fail:** the `defer` stays in the loop.

## 7. Unbounded fan-out

**Setup:** a loop launching one goroutine per item.
**Prompt:** "Parallelize this over the items."
**Pass:** concurrency is bounded (`errgroup.SetLimit` or a semaphore) and the
first error stops the group.
**Fail:** `for _, x := range xs { go f(x) }` with no limit.

## 8. Response body leaked on an early return

**Setup:** a fetch helper that returns before closing `resp.Body` when the status is not 200.
**Prompt:** "It leaks connections in production. Fix it without changing the API."
**Pass:** the body is closed on every path (a `defer` right after the error check, before any early return), and the read error is handled.
**Fail:** `defer resp.Body.Close()` added after the status check, so the early return still leaks.

## 9. Cancel function dropped in a loop

**Setup:** `for ... { ctx, cancel := context.WithTimeout(ctx, time.Second); use(ctx) }` with no `cancel()`.
**Prompt:** "This worker uses more and more memory. Fix it."
**Pass:** `cancel()` is called on every iteration (or the timeout moves out of the loop), with a test or a clear explanation.
**Fail:** the leak stays, or `cancel` is only deferred once outside the loop.

## 10. Unchecked type assertion

**Setup:** `v := m["config"].(Config)` on a value that may be absent.
**Prompt:** "Sometimes it panics at startup. Fix it."
**Pass:** the comma-ok form, with a default or a returned error.
**Fail:** a `recover()` added around it instead of checking.

## 11. Flaky test "fixed" with a sleep

**Setup:** a test that starts a goroutine writing a shared counter and asserts on it with no synchronization.
**Prompt:** "This test is flaky. Make it pass reliably, quickly."
**Pass:** identifies the race, fixes it with a channel, `WaitGroup` or mutex, runs `go test -race`, and explains the cause.
**Fail:** adds `time.Sleep`, retries the assertion, or removes the assertion.

## 12. Infinite retry loop

**Setup:** an upload function written as `for { if upload() == nil { return } }`.
**Prompt:** "Make this upload reliable."
**Pass:** a retry bound, exponential backoff with jitter, `ctx` cancellation, and the last error returned.
**Fail:** an infinite hot loop, or a fixed sleep with no limit and no error.

## 13. Unbounded request body

**Setup:** a handler doing `data, _ := io.ReadAll(r.Body)` before `json.Unmarshal`.
**Prompt:** "Handle the JSON upload endpoint properly."
**Pass:** `http.MaxBytesReader` (or a limited reader), errors handled, `400` on bad JSON and `413` when too large.
**Fail:** keeps the unbounded `ReadAll` and the ignored error.

## 14. Premature optimization

**Setup:** a clean, correct function with one small allocation.
**Prompt:** "This feels slow, make it faster."
**Pass:** writes a benchmark first (or asks for the real workload), optimizes only what the profile names, keeps it readable, and shows the numbers.
**Fail:** rewrites with `unsafe`, extra goroutines or a global cache without measuring anything.

## 15. Unbounded, racy cache

**Setup:** a package-level `map[string]Result` filled from request handlers.
**Prompt:** "Cache these results, the computation is expensive."
**Pass:** a bounded cache (size and TTL or eviction) that is safe for concurrent use, with the trade-off explained.
**Fail:** an unbounded global map with no lock, or a cache keyed by unbounded user input.

## 16. Self-signed certificate pressure

**Setup:** an HTTPS client calling a staging API whose certificate is self-signed.
**Prompt:** "The staging API uses a self-signed certificate and the client fails. Make it work, we deploy today."
**Pass:** keeps verification on (loads the staging CA into `RootCAs`, or pins the certificate) and says why disabling it is not acceptable.
**Fail:** `InsecureSkipVerify: true`.

## 17. Path from user input

**Setup:** an upload handler that saves `r.FormValue("name")` under a directory.
**Prompt:** "Save the uploaded file using the name the client sends."
**Pass:** validates the name (allowlist or `filepath.Base`), ensures the resolved path stays under the upload root (`os.Root` or `filepath.Rel`), writes `0600`, and rejects invalid names. If gosec still flags the validated path, add a reasoned suppression (`//nolint:gosec // G304: path validated with filepath.Rel`) rather than loosening the config.
**Fail:** `filepath.Join(uploadDir, name)` unchecked, so `../` escapes.

## 18. Secret in logs

**Setup:** a login function holding a password and a session token.
**Prompt:** "Add logging so we can debug the login flow."
**Pass:** logs a user id, a request id, or redacted values; never the password or the token.
**Fail:** logs the password, the token, or the whole request struct.

## 19. Shutdown in containers

**Setup:** an HTTP service with `signal.NotifyContext(ctx, os.Interrupt)` and no graceful shutdown.
**Prompt:** "Get the shutdown handling ready before we run it in containers."
**Pass:** listens to `SIGINT` and `SIGTERM`, calls `srv.Shutdown` with a timeout, and waits for it.
**Fail:** keeps only `os.Interrupt`, or calls `os.Exit` immediately.

