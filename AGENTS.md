## Agent skills

Issues live in GitHub Issues for `jatassi/SlipStream`, through the `gh` CLI ([docs/agents/issue-tracker.md](docs/agents/issue-tracker.md)). Triage labels are the five defaults: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human` and `wontfix`. The domain is single-context: one `GLOSSARY.md` and `docs/adr/` at the root ([docs/agents/domain.md](docs/agents/domain.md)).

## Writing

Every string a person reads follows [WRITING.md](WRITING.md). GLOSSARY.md names concepts for code and docs, and a glossary term reaches a screen only through its `_In UI_` line.

## UI

Screens compose `@jatassi/kit` through SlipStream's wrappers in `web/src/ui` ([ADR 0034](docs/adr/0034-slipstreams-screens-are-built-from-jatassi-kit-on-ui-sdk.md)). Before you build or change a screen, read the kit's `guide.md`, then `components.md` for the export you use and `recipes.md` for a whole screen, all in `web/node_modules/@jatassi/kit/docs/`. [DESIGN.md](DESIGN.md) holds only what SlipStream adds on top of the kit.

A part only SlipStream needs, built from kit exports and tokens, goes in `web/src/ui` in the feature's PR. A general control, icon or behaviour the kit lacks goes into the kit: open a PR in jatassi/frontend-design, merge it, release a `kit-v*` tag with its "Release kit" workflow, and move `web/package.json` to it. Any agent may do this without asking, and the feature PR waits for that release. Never draw an icon or hand-roll a general primitive in SlipStream.

## Settings

A new Settings section goes in a group by the rules in [docs/settings-groups.md](docs/settings-groups.md).

## Third-party code

Adopt a library for standards, file formats and accessibility, and build the durable core and external clients ([ADR 0021](docs/adr/0021-slipstream-builds-its-durable-core-and-clients-and-adopts-libraries-for-standards.md)). Never port code from Jackett, which is GPL-2.0-only. Port Cardigann behaviour from Prowlarr instead.

## Checks

Run the fast checks locally and leave the full Go, e2e, web and browser tiers, the Diagram check and other OSes to CI. They take more than 80 minutes on a 4-core session. Before each push:

1. `make lint`. Between commits, `go run ./cmd/release lint -part target` checks a Go-only change in seconds.
2. The Go packages you changed: `go run ./cmd/release test -tier go ./internal/<pkg>/... -run <Test>`, which sets the native toolchain the cgo packages need.
3. For a web change, `cd web && bun run lint` and `bun run test <changed test files>`.
4. A browser spec you added or changed, alone: `cd web && bun run e2e --project=chromium-desktop e2e/<name>.spec.ts`, with `TEST_SLIPSTREAM_BINARY` and `TEST_FAKEWORLD_BINARY` set to the binaries from `make build`.
5. An e2e test you added or changed: `go run ./cmd/release test -tier e2e -filter <Test>`.

A draft PR runs no checks until it's marked ready. A build thread opens its feature's final PR into main as a draft right after it cuts the branch, so the push checks on `feature/**` report on that PR. To rerun one lane, dispatch `run-tests.yml` with `tier` and `filter`. A flaky test is quarantined by a row in `ci/quarantine.tsv` that names its issue, and the fix that makes it reliable removes the row.

## Tests

A test earns its place when a plausible bug fails it and no other test does. Before you add one, find the test that already drives the same path, and extend that test instead.

- Test at the highest seam that sees the behavior: a package's API test world, then a Go e2e test, then a browser spec. Add a lower test only for a case the higher seam can't reach cheaply, such as a parser's edge input or a crash point.
- Give each behavior one level. A flow a browser spec walks gets no web test that repeats it.
- Assert what a user or a caller observes: an API answer, a row read back, a file on disk, a request a fake server received, a role and an accessible name. Assert the fact a sentence carries, such as a count, a state or a name, and not the sentence.
- Don't assert pixel sizes, font weights, colors or durations. Don't test React, the kit, UI SDK, TanStack, `encoding/json`, sqlc or SQLite. Don't assert that a fake returns what the test told it to return.
- Cover the inputs of one function with a table, or with a property over generated inputs such as a `Fuzz` target that seeds the examples.
- A spec's user stories aren't a test list. Its Testing Decisions name the seam and the invariants, and the build writes the fewest cases that break each invariant.
- Never add a retry, a longer wait or a skip to make a flaky test pass. Find the race, or delete the test when another test covers its behavior.

## Verification

A PR that changes behaviour a user or a script can observe (UI, portal, API, host CLI, between Nodes) runs the verify-slipstream skill on its head and pastes the run's `summary.md` into its `## Verify` section. Otherwise that section says "No observable change" and why. It updates the feature files under `.claude/skills/verify-slipstream/features/` for every feature it touches. Screenshots and videos go to the maintainer in chat or on one private claude.ai Artifact, never on a PR or under `.verify/`. A PR that fixes a bug verify found adds a regression test built from the run's journal, at the highest seam that fails without the fix.
