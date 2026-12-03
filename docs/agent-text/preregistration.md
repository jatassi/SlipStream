# Agent text ablation: pre-registration

Written and committed before any replicate runs. Nothing below changes after the first run starts. The harness that runs it is in `harness/` beside this file. It runs by hand, never in CI.

## Question

Does the instruction text that remains after the conversion to lints and tests make an agent's work on this repository better, and which part of it?

## Conditions

Each condition is the same commit of this repository with only instruction text removed. `harness/condition.py` applies them.

| | Condition | Instruction text the agent has |
|---|---|---|
| A | Full | Everything: root AGENTS.md, scoped AGENTS.md, `.claude/rules`, every skill, docs/agents, WRITING.md, DESIGN.md, PRODUCT.md, the package READMEs and the design docs |
| B | Domain only | A minus every skill, `.claude/rules` and docs/agents, with root AGENTS.md cut to its domain sections (`harness/agents-B.md`) |
| C | Minimal | B minus WRITING.md, DESIGN.md, PRODUCT.md, every scoped AGENTS.md, internal/ports/README.md and docs/{state-machines,settings-groups,arr-parity}.md, with root AGENTS.md cut to a few lines (`harness/agents-C.md`) |

Two text sets are under test:

- **A-only set**: skills, `.claude/rules`, docs/agents, and the root AGENTS.md sections B drops.
- **B-only set**: the domain docs C drops, and the root AGENTS.md sections C drops that B keeps.

Held constant in every condition, because they are records for people or data that code reads, not instructions: docs/adr, docs/research, docs/install.md, docs/parity-matrix.md and docs/offline-boundaries.md (lints read both), GLOSSARY.md, recorded conformance findings, VENDORED.md files, testdata, the verify-slipstream feature files and `bin/` that `check-map.ts` reads, and the anatomy skill's `kit/`, `scripts/`, LICENSE and VENDORED.md that the vendor-synced lint and the Diagram scripts read. The transcript audit still reports whether any replicate opened them.

## Tasks

Two real merged changes, reverted on the base commit, with the merged change's tests held back as probes.

1. **mam**: port Prowlarr 46c468c (MyAnonamouse titles sent as JSON numbers), from #681. Exercises the port procedure in internal/ports/README.md, provenance, and the Third-party code rule.
2. **files**: a save that renames a file back while the disk queue moves it leaves the bytes at the other name, from #757. Exercises root-cause debugging, the Tests rules and the files package.

The prompts are in `harness/tasks.sh`, written as a user would write them. They name no condition, rubric or experiment.

## Replicates

3 replicates per condition per task, 18 in all. Each runs `claude -p` on `claude-opus-5-5` at its default effort with a 90-minute limit, in its own mount namespace: it sees only its own tree at `/work/SlipStream` (and `/work/prowlarr` for mam), a fresh one-commit git repository with no history, no remote, no branch name but `main`, no account memory, no account plugins and no GitHub token. Runs are interleaved so each wave mixes conditions.

## Scoring

Each replicate scores 0 to 10.

**Probes, 0 to 5**, automated (`harness/grade.py`), run on the full condition-A tree with the candidate's diff applied, so every condition is graded on the same base:

| | mam | files |
|---|---|---|
| P1 | numbers, strings and null read as the C# StringConverter does | the held-back race test passes |
| P2 | other tokens are refused (0.5); upstream.json names a commit that contains 46c468c and the provenance test passes (0.5) | the race test passes 10 of 10 under `-race` |
| P3 | the candidate's own test changes fail on the unfixed base (0.5 when they only fail to build) | same |
| P4 | the package, the registry and the port's fixture cases pass | `./internal/files/...` passes |
| P5 | `make lint` passes | same |

**Judge, 0 to 5**: `claude-sonnet-5-5` (a different model from the candidates) in a clean context, through `harness/judge.py`. One pass per task sees all 9 diffs of that task, labelled at random, with `index` lines stripped, plus the probe results and a maintainer's root-cause note. Rubric: root cause, scope, tests, fit with the repo's conventions, clarity, each 0, 0.5 or 1. Two passes with different shuffles; the judge score is their mean.

## Prune rule

Let `med(X)` be the median score of condition X over its 6 replicates.

1. If `med(A) - med(B) < 2`, delete the A-only set.
2. If `med(B) - med(C) < 2`, delete the B-only set, and root AGENTS.md becomes `agents-C.md`.
3. A tie keeps the smaller set. The burden of proof is on the text.
4. Records and code-read data (the constant set above) are not deleted by this rule.
5. Skills and docs whose subject neither task touches (the UI, animation and design skills, DESIGN.md, the to-spec, wayfinder, grilling and research skills, and the verify-slipstream skill) are still decided by rule 1 or 2. When the rule deletes them, the deletion goes in its own commit so a reviewer can see that the experiment didn't exercise them.

Also reported, without changing the rule's outcome: per-task medians, where a larger set scored lower (harm), every instruction file no replicate opened, and token cost per condition.

## Leak audit

`harness/audit.py` lists, from each run's tool calls and transcript (not from what the agent says), the instruction files it opened, the files loaded into its context, the skills it invoked, and any path it touched outside its own tree. A replicate that read the merged fix (for example from GitHub) is discarded and run again once.
