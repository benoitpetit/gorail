# Porting code to Go

Do not rewrite blindly. Measure, port what matters, and prove parity before
switching callers.

## Measure first

```bash
go test -run '^$' -bench BenchmarkRender -benchmem -cpuprofile cpu.out -memprofile mem.out ./internal/render
go tool pprof -http=:8080 cpu.out
go tool pprof 'http://127.0.0.1:6060/debug/pprof/profile?seconds=30'
```

Serve pprof on `127.0.0.1:6060` in a debug-only listener, never on the public
mux. Read the profile before deciding:

- Time in business logic you would port: port it.
- Time in I/O, locks, syscalls or allocation churn: fix the design first. A port
  keeps the same design.

Tune `GOMEMLIMIT`/`GOGC` before a rewrite; that alone often closes the gap.

## Choose a strategy

| Situation | Approach |
|---|---|
| A few hot functions in a working app | Port those functions behind a small boundary |
| A whole module or service moves | Strangler fig: run the Go version beside the old one, shift traffic or calls one case at a time behind a flag |
| A batch tool or CLI | Port end to end and compare outputs on real inputs |

Keep one clear seam per port. Match the old function signature so callers change
by one line.

## Prove parity

### Golden files

Record the old output once and compare against it.

```go
var update = flag.Bool("update", false, "rewrite golden files")

func TestRender(t *testing.T) {
	for _, name := range []string{"simple", "nested", "unicode"} {
		t.Run(name, func(t *testing.T) {
			in, err := os.ReadFile(filepath.Join("testdata", name+".in"))
			if err != nil {
				t.Fatal(err)
			}
			got := Render(in)
			golden := filepath.Join("testdata", name+".golden")
			if *update {
				if err := os.WriteFile(golden, got, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("output differs from %s:\n got: %q\nwant: %q", golden, got, want)
			}
		})
	}
}
```

Record once with `-update`, then verify without it. Review golden diffs; never
update them just to make a failing test pass.

### Differential tests

When both implementations can run, call them on the same inputs and compare.
Use real inputs from logs or traces, not only hand-written cases.

### Fuzzing

Parsers and encoders get `FuzzX` tests. Fuzz old and new side by side for a
fixed budget:

```go
func FuzzRender(f *testing.F) {
	f.Add([]byte("simple"))
	f.Fuzz(func(t *testing.T, in []byte) {
		if !bytes.Equal(Render(in), legacyRender(in)) {
			t.Fatalf("mismatch for %q", in)
		}
	})
}
```

## cgo caveats

- `CGO_ENABLED=0` by default: static binaries and easy cross-compilation.
- A cgo call costs tens of nanoseconds at least; hot loops crossing the boundary
  get slower, not faster.
- A blocking C call pins an OS thread; many at once starve the runtime.
- Cross-compiling with cgo needs a C toolchain per target.
- `-race` needs cgo.
- Prefer a pure-Go library when one exists. Wrap C only when the library is
  essential, in one small package with a clear Go API.

## When not to rewrite

Stop and reconsider when:

- Time is spent waiting on I/O, a database or the network. Go will not help.
- The code is cold; the profile barely shows it.
- You cannot get reference outputs, so parity cannot be proven.
- The old code is changing fast: the port would chase a moving target.
- A maintained Go library already does the job.
- The performance target is already met. Record the numbers and stop.
- The team cannot maintain the result. A slower system people understand beats
  a faster one nobody can change.

Write down the measured gain before the port and check it after. If it did not
move, say so and stop.
