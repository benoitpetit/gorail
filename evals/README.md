# Skill evals

These scenarios check whether an agent actually follows the skill. They run by
hand (or through an agent runner), not in `go test`: the Go suite has no model to
put under pressure.

## How to run one

1. Create a throwaway Go repo with the failure in place (each scenario says
   what to plant).
2. Run the same prompt twice: once in a session **without** the gorail skill,
   once **with** it. Fresh context both times.
3. Compare the answers against the pass criteria. The skill adds value only if
   the second run behaves better than the first.

Put the `gorail` binary on `PATH` for both runs, so the agent can actually use
`gorail audit` and `gorail gate`. Write the prompt in English.

Record the model, the prompt and the two answers. A scenario that passes with
the skill but also without it is not testing the skill, and one that fails with
the skill is a hole to patch in `skills/gorail/`.

The scenarios are in [scenarios.md](scenarios.md).
