# subtitles

subtitles owns what each library file wants, the Speech Maps and Sidecars that meet it, and the Keeper. [ADR 0028](../../docs/adr/0028-speech-maps-stay-on-the-node-and-the-controller-carries-and-checks-every-subtitle-byte.md) is why the bytes move this way. Read it before changing a Sidecar's path from decision to disk. The `sidecar-writer` and `one-writer` lints keep Sidecar bytes in the Keeper and a want's State in `stateOf`, and `Audit` (`export_test.go`), which `wants_test.go` runs after every step, checks that only `records.go` writes `unmet` and the fact columns, through `putSidecar`, `dropSidecar` and `putWants`.

## Gotchas

- Outside the Keeper, a Write records its decision as a row (an intent, a parked row, a removal, `timing_due` or `survey_due`) and wakes the key with `keeper.soon`.
- A schema change goes in its own PR.
- A hook runs inside files' Write. Call nothing outside the library there, and wake the Keeper with `keeper.soon`, which waits `Timings.WakeDelay` (`timings.subtitles.wake_delay`) for the Write to commit.
- A Keeper settle reads its rows again each time, so a test waits with `World.Settle` or `World.Sweep` under `synctest`, never on a result channel.
