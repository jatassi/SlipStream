## Agent skills

### Issue tracker

Issues live in GitHub Issues for `jatassi/SlipStream`, managed with the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

The five default triage labels, each named after its role: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human` and `wontfix`.

### Domain docs

Single-context: one `GLOSSARY.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.

## Writing

Every string a person reads follows [WRITING.md](WRITING.md). Its Scope section lists those strings, and its Reviewing section sets how a review checks them. GLOSSARY.md names concepts for code and docs and isn't a UI word list. Before you add or change a string a person reads, read WRITING.md's House words in copy section, which lets a glossary term onto a screen only through its `_In UI_` line.

## UI

Screens compose `@jatassi/kit` through SlipStream's wrappers in `web/src/ui` ([ADR 0034](docs/adr/0034-slipstreams-screens-are-built-from-jatassi-kit-on-ui-sdk.md)). Before you build or change a screen, read the kit's `guide.md`, then `components.md` for the export you use and `recipes.md` for a whole screen, all in `web/node_modules/@jatassi/kit/docs/`. [DESIGN.md](DESIGN.md) holds only what SlipStream adds on top of the kit. The kit's motion rules win over a skill's springs. Copy that a kit component renders comes from SlipStream's props, and follows WRITING.md like any other string.

When a screen needs a component SlipStream doesn't have, decide where it lives before you build it. A part that only SlipStream needs, put together from kit exports and tokens (a PIN field, a Node header), goes in `web/src/ui` in the feature's own PR. A general control, icon or behaviour the kit lacks goes into the kit: open a PR in jatassi/frontend-design, merge it, release a new `kit-v*` tag with its "Release kit" workflow, and move `web/package.json` to it. Any agent may do this whenever its work needs it, without asking. The feature PR waits for that release. Never draw an icon or hand-roll a general primitive in SlipStream.

## Settings

A feature that adds a Settings section places it in a group by the rules in [docs/settings-groups.md](docs/settings-groups.md), and updates that doc's table in the same PR.

## Third-party code

Adopt a library for standards, file formats and accessibility, and build the durable core and external clients ([ADR 0021](docs/adr/0021-slipstream-builds-its-durable-core-and-clients-and-adopts-libraries-for-standards.md)). Never port code from Jackett, which is GPL-2.0-only. Port Cardigann behaviour from Prowlarr instead.

## Checks

Run the fast checks locally and leave the full tiers to CI. On a 4-core cloud session the full tiers take more than 80 minutes (the Go tier about 21, e2e 18, web 8, browser 30 for Chromium alone). A draft PR runs no checks until it's marked ready for review. A wave PR into a feature branch gets the linux-amd64 build, lint, Go and web checks for a fast answer, and each push to `feature/**` (each wave merge) runs the train: the e2e and browser tiers on linux-amd64, and the platform suite on Windows, macOS and linux-arm64. A build thread opens the feature's final PR into main as a draft right after it cuts the branch, because the train's checks land on that PR's head and its PR subscription then wakes the thread on a red train. Marking the PR ready runs the merge check: the wave's and the train's checks, and lint on Windows and macOS. The daily check on main runs the online conformance tests every day, and the full matrix when main's tree has changed since the last full run that passed or that run is 7 or more days old. A failure opens or updates an issue that names the failed jobs and the commits merged since that run. When you add code that only some OSes build, or a `runtime.GOOS` comparison, register a test that runs it in the platform suite's list, `cmd/release/internal/platform`, which `make lint` enforces. A flaky test is quarantined by a row in `ci/quarantine.tsv` that names its issue and expires 14 days later. The blocking lanes then leave it out and the non-blocking Quarantined tests job runs it, the daily check proposes the rows and fails while one has expired, nobody adds a row without an issue, and the fix that makes the test reliable removes the row.

Before each push, run:

1. `make lint`. Between commits, `go run ./cmd/release lint -part target` checks a Go-only change in seconds.
2. The Go packages you changed: `go run ./cmd/release test -tier go ./internal/<pkg>/... -run <Test>`. The release command sets the native toolchain that the cgo packages need.
3. For a web change, `cd web && bun run lint` and `bun run test <changed test files>`.
4. For a browser spec you added or changed, that file alone: `cd web && bun run e2e --project=chromium-desktop e2e/<name>.spec.ts`, with `TEST_SLIPSTREAM_BINARY` and `TEST_FAKEWORLD_BINARY` set to the binaries from `make build`.
5. For an e2e test you added or changed, `go run ./cmd/release test -tier e2e -filter <Test>`.

Don't run locally the whole Go, e2e, web or browser tier, the Diagram check (unless you changed the Diagram roots) or another OS or engine. CI runs them. To run one lane again, dispatch the Run tests workflow, `run-tests.yml`, with `tier` and `filter`. Mark the final PR ready after you merge main and run the checks above.

## Tests

A test earns its place when a plausible bug fails it and no other test does. Before you add one, find the test that already drives the same path, and extend that test instead.

- Test at the highest seam that sees the behavior: a package's API test world, then a Go e2e test, then a browser spec. Add a lower test only for a case the higher seam can't reach cheaply, such as a parser's edge input or a crash point.
- Give each behavior one level. A flow a browser spec walks gets no web test that repeats it.
- Assert what a user or a caller observes: an API answer, a row read back, a file on disk, a request a fake server received, a role and an accessible name. Assert the fact a sentence carries, such as a count, a state or a name, and not the sentence. WRITING.md review and the copy lints check copy.
- Don't assert pixel sizes, font weights, colors, durations, class names or element nesting. Don't test React, the kit (`@jatassi/kit`), UI SDK, TanStack, `encoding/json`, sqlc or SQLite. Don't assert that a fake returns what the test told it to return.
- Cover the inputs of one function with a table, or with a property over generated inputs such as a `Fuzz` target that seeds the examples. Don't write one test per example.
- A spec's user stories aren't a test list. Its Testing Decisions name the seam and the invariants, and the build writes the fewest cases that break each invariant.
- Never add a retry, a longer wait or a skip to make a flaky test pass. Find the race, as PRs #535 and #663 did, or delete the test when another test covers its behavior.
- Deleting a test that no bug would fail is a good change.

## Verification

Every PR that changes behaviour a user or a script can observe (UI, portal, API, host CLI, between Nodes) runs the verify-slipstream skill on the PR's head and pastes the run's `summary.md` into the PR's Verify section. Screenshots and videos go to the maintainer inline in chat, or on one private claude.ai Artifact when there are more than a few, and the PR carries only that link. Never attach media to a PR or commit anything under `.verify/`. The same PR updates or adds the feature files under `.claude/skills/verify-slipstream/features/` for every feature it touches and runs `bin/check-map.ts`. A PR that marks a parity row shipped cites it from a sub-feature. A PR that fixes a product bug verify found adds a regression test built from the run's journal, at the highest seam that fails without the fix, or extends the test that already drives that path. A PR with no observable change says "No observable change" and why. The rule is per PR, not per spec.
