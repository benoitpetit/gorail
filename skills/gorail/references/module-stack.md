# A Go module stack that ages well

Prefer the standard library. Add a module only when it removes code you would
otherwise own. Pick one option per row and keep it across the repo.

| Need | Default | Alternatives | Why |
|---|---|---|---|
| CLI with subcommands | `github.com/spf13/cobra` | `github.com/urfave/cli/v3` | Cobra has the widest adoption and shell completion; urfave is lighter |
| Tiny CLI | stdlib `flag` | none | One command, a few flags |
| Logging | stdlib `log/slog` | none | JSON handler for services, text for CLIs; skip zap/zerolog until a benchmark says otherwise |
| HTTP server | stdlib `net/http` `ServeMux` | `github.com/go-chi/chi/v5` | Go 1.22+ mux does methods and wildcards; chi adds groups and middleware |
| Database driver | `github.com/jackc/pgx/v5` | `database/sql` with the pgx adapter | pgx is the Postgres default; keep `database/sql` at boundaries if tests need it |
| Typed queries | `sqlc` | hand-written pgx | Agents write SQL reliably; generated code is checked |
| ORM | none | `gorm.io/gorm` | ORMs hide the query an agent must read and tune |
| Concurrency groups | `golang.org/x/sync/errgroup` | stdlib `sync.WaitGroup` | `SetLimit` bounds fan-out |
| Dedup in-flight calls | `golang.org/x/sync/singleflight` | none | Collapses concurrent identical lookups |
| Testing | stdlib `testing` + table tests | `github.com/stretchr/testify` | Testify is fine; one assertion style per repo |
| Struct diffs | `github.com/google/go-cmp/cmp` | none | Readable diffs instead of `reflect.DeepEqual` |
| Config | `flag` + env, or `github.com/caarlos0/env/v11` | `koanf`, `envconfig` | Viper brings many dependencies and global state |
| File watching | `github.com/fsnotify/fsnotify` | none | Debounce: one save can emit several events |
| TUI | `github.com/charmbracelet/bubbletea` + `lipgloss` + `bubbles` | `github.com/rivo/tview` | Bubble Tea follows the Elm model |
| Desktop GUI | `github.com/egoist/mygo` | `fyne.io/fyne/v2`, `gioui.org`, `wails` | Pure Go, no cgo; pre-1.0, pin the version |
| Golden files | `go-cmp` + `testdata/*.golden` | `gkampitakis/go-snaps` | See the parity pattern in [porting-to-go](porting-to-go.md) |
| Property tests | stdlib `FuzzX` | `pgregory.net/rapid` | Fuzzing is built in; rapid is for stateful properties |

## Rules

- A new dependency needs a reason in the commit message, and a `govulncheck`
  run after it.
- Do not wrap the standard library with no second implementation.
- Interfaces belong to the consumer. No mock generator until a package has
  several real implementations.
- Pin versions in `go.mod`; no `@latest` in build scripts.
