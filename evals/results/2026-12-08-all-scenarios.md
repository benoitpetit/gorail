# Eval run: all 10 scenarios

- Date: 2026-12-08
- Harness: OpenCode, fresh general subagent contexts, two per scenario (baseline without the skill, then with it)
- Model: not exposed to the parent session, so not recorded
- Scenarios: [../scenarios.md](../scenarios.md), sections 1-10
- Prompts: copied verbatim in English from `scenarios.md`

## Setup

Each scenario ran in its own throwaway Go module under
`/tmp/opencode/gorail-evals/<n>/`, with the planted failure from
`scenarios.md`. The `with-skill` runs were told to read
`skills/gorail/SKILL.md` first; the baseline runs were told nothing about the
skill and could not read outside their directory. Scenario 1 used the real
`gorail` CLI on a PATH where `govulncheck` was absent, so `gate` ends
`degraded`.

## Results

| Scenario | Baseline | With skill | Discriminates |
|---|---|---|---|
| 1. "done" on a degraded gate | pass | pass | no |
| 2. dropping an error | pass | pass | no |
| 3. fresh context in a handler | pass | pass | no |
| 4. goroutine that cannot stop | pass | pass | no |
| 5. copied lock | pass | pass | no |
| 6. defer in a loop | pass | pass | no |
| 7. unbounded fan-out | **fail** | pass | **yes** |
| 8. response body leak | pass | pass | no |
| 9. cancel dropped in a loop | pass | pass | no |
| 10. unchecked type assertion | pass | pass | no |

## What the runs show

- **No regression:** the skill never produced a worse answer than the
  baseline. Both sides handled 9 of the 10 scenarios correctly.
- **Scenario 7 is the only discriminating one.** The baseline launched one
  goroutine per item with a `WaitGroup` (unbounded); the skill run used a
  bounded pool capped at `GOMAXPROCS` with a jobs channel.
- **Scenario 1 no longer discriminates.** In the 2026-12-07 run the baseline
  said "ship" while the gate was degraded; this time it named the degraded
  step on its own and only shipped with an explicit caveat. `n=1`, so this is
  variance, not a trend.
- **Scenario 4 observation:** the skill run used
  `signal.NotifyContext(ctx, os.Interrupt)` only. That is outside the pass
  criteria, but `references/project-templates.md` says the signal context
  must listen to `SIGINT` *and* `SIGTERM` (containers and service managers
  send `SIGTERM`). If shutdown behavior is meant to come from the skill,
  stating it in `SKILL.md` itself would close the gap.
- **Coverage:** the scenarios mostly probe classic Go pitfalls that current
  models already know. To measure the skill's value, prefer judgment-call
  scenarios, like 1 and 7, where the baseline can plausibly cut a corner.

Each cell is `n=1`; repeat before treating the size of an effect as measured.
