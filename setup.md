# Set up gorail

Instructions for an AI agent asked to "set up
https://github.com/benoitpetit/gorail/setup.md". Follow them in order, check each
step, and stop on a real error instead of guessing.

## What you install

- `gorail`: one Go binary (`audit`, `gate`, `doctor`, `init`, `new`, `clean`,
  `install`).
- The embedded agent skill, copied into the skill directory of the agent(s) on
  this machine.

## 1. Check Go

`go version` must print go1.24 or newer. If Go is missing or older, install it
first (https://go.dev/dl/ or the system package manager) and put it on `PATH`.
Do not continue with an older toolchain.

## 2. Install the CLI

```bash
go install github.com/benoitpetit/gorail/cmd/gorail@latest
```

Make the Go bin directory reachable in this shell:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

Add that line to the user's shell rc (`~/.bashrc`, `~/.zshrc`, or the fish
equivalent) only if it is not already there. If `GOBIN` is set, use it instead
of `$(go env GOPATH)/bin`.

## 3. Install the skill

List the targets and what is detected on this machine:

```bash
gorail install --list
```

Then choose where to install:

```bash
gorail install --target opencode           # one agent
gorail install --target claude,hermes      # several
gorail install --all                      # every known agent
gorail install --project DIR              # project-local .agents/skills
```

The known targets are `claude`, `codex`, `gemini`, `cursor`, `opencode`,
`hermes` and `agents` (the shared `.agents` directory). Without `--target`,
`--all` or `--project`, only the detected agent directories are installed.

## 4. Verify

```bash
gorail --help
gorail doctor
```

`doctor` may report optional tools as missing (`golangci-lint`, `govulncheck`,
`goimports`, ...). Report them with their install hints; do not install tools
the user did not ask for.

## Rules

- Install only under the user's home directory. Never use `sudo`.
- Do not overwrite an existing skill without asking the user first.
  `gorail install` refuses by default; ask, then re-run with `--force`.
- If a command fails, show the error and stop; do not retry blindly.
