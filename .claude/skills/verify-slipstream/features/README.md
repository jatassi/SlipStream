# SlipStream verification map

This directory is the maintained source for verifying what a SlipStream user or script can observe. Each feature file is one user-facing feature, named in [GLOSSARY.md](../../../../GLOSSARY.md) words, with the recipe that proves it. Find the file for what you changed with `grep -l` over this folder, or `head -n 3 *.md` for every title and summary.

## Baseline

- The `home` Scenario launched from a `go run ./cmd/release build` binary, with `RUN`, `FW` and `PW` set as in the skill's Launch.
- `$FW doctor $RUN` passing all six checks.
- The `{runId}-admin-desktop` session open, signed in as the manifest's Admin (Ada Okafor, `ada@example.test`) and on Home, as in the skill's Drive.
- A feature that needs another Scenario names it in its Preconditions. `fakeworld scenarios` prints what each catalog Scenario's world holds.

## Conventions

- Start each recipe from the baseline unless its Preconditions say otherwise. Recipes that change the library or a Node (search-and-grab, pairing, live-updates) want a fresh run, or a run where they come last.
- Run every command through `$FW exec $RUN` or a fakeworld verb, from the worktree root, so the journal and `summary.md` hold it.
- Target the UI by role and accessible name. Treat every quoted name and command as literal.
- Address the API and the browser through manifest tokens: `{nodes.home.url}`, `{nodes.home.browserUrl}`, `{apiKey}`.
- Recipes are written for `bash`; quote `{...}` tokens the way they appear.

## Proof standards

- Capture the action and the resulting state: an ARIA snapshot and a screenshot before and after, under `proof/<feature>/<sub-feature>/`.
- Prove each side effect where it lands: `fs match` for files, `announces` and `seeding` for the tracker, `sse` for the live stream, and an API read for stored state.
- Drive the real user path. Cues and fault rules act on the world outside every Node and never on a Node's database or files.
- Record the sub-feature id and the entry point with each proof by its proof dir.
- Report an entry point you couldn't drive with the command you tried and the precondition it lacked, never as verified through another one.

## Feature entry contract

`make lint` runs `bin/check-map.ts`, which holds each file to its shape (an H1 and a paragraph, then `Sub-features`, `How to get to it (user POV)`, `Driving it with <harness>` from `Preconditions:`, and `Gotchas`), each sub-feature to a unique `` `id` ``, every shipped parity row to a citing sub-feature, and every route, app path and Scenario a file names to the code. Beyond that:

- Each sub-feature cites the `P-###` rows it proves.
- How to get to it lists every entry point, per shell where desktop and phone differ, plus the API and host CLI.
- Driving pairs each user action with exact commands and the observable result.
- Gotchas lists traps that waste or invalidate a run.
