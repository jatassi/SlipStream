# SlipStream

A Go backend (`cmd/`, `internal/`) and a React web app (`web/`, run with bun).

- Before a push, run `make lint` and the tests of the packages you changed: `go run ./cmd/release test -tier go ./internal/<pkg>/... -run <Test>`, which sets the native toolchain the cgo packages need. For web changes, `cd web && bun run lint` and `bun run test <changed test files>`.
- Leave the full Go, e2e, web and browser tiers to CI.
