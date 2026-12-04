# SlipStream

A Go backend (`cmd/`, `internal/`) and a React web app (`web/`, run with bun).

- Before a push, run `make lint` and the tests of the packages you changed: `go run ./cmd/release test -tier go ./internal/<pkg>/... -run <Test>`, which sets the native toolchain the cgo packages need. For web changes, `cd web && bun run lint` and `bun run test <changed test files>`.
- Leave the full Go, e2e, web and browser tiers to CI.

## UI

Screens compose `@jatassi/kit` through SlipStream's wrappers in `web/src/ui` ([ADR 0034](docs/adr/0034-slipstreams-screens-are-built-from-jatassi-kit-on-ui-sdk.md)). Before you build or change a screen, read the kit's `guide.md`, then `components.md` for the export you use and `recipes.md` for a whole screen, all in `web/node_modules/@jatassi/kit/docs/`. [DESIGN.md](DESIGN.md) holds only what SlipStream adds on top of the kit.

A part only SlipStream needs, built from kit exports and tokens, goes in `web/src/ui` in the feature's PR. A general control, icon or behaviour the kit lacks goes into the kit: open a PR in jatassi/frontend-design, merge it, release a `kit-v*` tag with its "Release kit" workflow, and move `web/package.json` to it. Any agent may do this without asking, and the feature PR waits for that release. Never draw an icon or hand-roll a general primitive in SlipStream.

## Verification

A PR that changes behaviour a user or a script can observe (UI, portal, API, host CLI, between Nodes) runs the verify-slipstream skill on its head and pastes the run's `summary.md` into its `## Verify` section. Otherwise that section says "No observable change" and why. It updates the feature files under `.claude/skills/verify-slipstream/features/` for every feature it touches. Screenshots and videos go to the maintainer in chat or on one private claude.ai Artifact, never on a PR or under `.verify/`. A PR that fixes a bug verify found adds a regression test built from the run's journal, at the highest seam that fails without the fix.
