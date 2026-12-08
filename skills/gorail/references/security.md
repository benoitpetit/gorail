# Security boundaries

Security is a set of defaults, not a review step: validate at the boundary,
fail closed, give least privilege, and never log or hardcode a secret. `gosec`,
`govulncheck` and the `depguard` bans catch part of it; this file is the rest.

## Inputs

- Validate length, format and range before use; reject early with a `4xx`.
- JSON: `http.MaxBytesReader` + `json.Decoder`. Use `DisallowUnknownFields`
  when the schema is strict. Decode numbers into the type you mean.
- Paths: never concatenate user input. `filepath.Clean` is not enough against
  `../`. Use `os.OpenRoot` / `os.Root` (Go 1.24+) for anything user-chosen, or
  check with `filepath.Rel` that the result stays under the allowed root.
- SQL: always placeholders (`db.QueryContext(ctx, q, id)`), never
  `fmt.Sprintf` into a query. The database user gets the least privilege it
  needs.
- Shell: `exec.CommandContext(ctx, name, args...)`, never `sh -c` with user
  data. Pass a minimal environment.
- HTML: `html/template` escapes; `text/template` does not. Never render user
  data with `text/template`.
- URLs from users: allowlist scheme and host, do not follow redirects blindly
  (SSRF), and never fetch cloud metadata addresses.
- Archives (`zip`, `tar`): validate every entry name; a `../` entry writes
  outside the destination (zip slip).
- Deserialization: JSON with a limit on untrusted input. `gob` is not safe on
  untrusted data.

## HTTP

- Server: `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`,
  `MaxHeaderBytes`, and a body limit per handler.
- Client: a `Timeout` on the client, a context on every request, TLS
  verification left on. `InsecureSkipVerify: true` is a finding.
- Auth: `crypto/subtle.ConstantTimeCompare` or `hmac.Equal` for tokens;
  `bcrypt`/`argon2id` for passwords. Cookies: `HttpOnly`, `Secure`,
  `SameSite`.
- CORS: explicit origins, never `*` with credentials.
- Error responses: a short message and status, never a stack trace or an
  internal path. Log the detail server-side.

## Secrets

- From the environment or a secret manager; never in source, tests or
  `go:embed`.
- No defaults like `"changeme"`: fail at startup when a secret is missing.
- Never log a token, password, cookie, key or full request body. Redact before
  logging and include secrets in no error message.
- `.env` stays out of git; rotate a secret that was ever committed.

## Crypto

- `crypto/rand` for keys and tokens, never `math/rand`.
- SHA-256+ for hashes, `bcrypt`/`argon2id` for passwords, `hmac.Equal` for
  comparisons.
- TLS `MinVersion: tls.VersionTLS12` (or 13) and the system roots.

## Process and resources

- Least privilege: no `sudo` in application code, no root container, no
  world-writable files (`0600` secrets, `0644` public, `0755` dirs).
- Bound the work: timeouts, size limits, rate limits, connection-pool limits.
  An unbounded input or goroutine is a denial-of-service bug.
- Recover a panic at the server boundary, log it and return `500`; a panic in
  a goroutine kills the process.
- Dependencies: few, pinned and maintained. Run `govulncheck ./...` after any
  change and keep `go.sum` clean.

## Before the gate

- Every external input is bounded.
- Every user path is cleaned and rooted.
- Every query is parameterized.
- Every secret comes from the environment and is never logged.
- Every client is verified and timed out.
- Every error path returns a safe message.
