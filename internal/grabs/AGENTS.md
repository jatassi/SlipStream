# grabs

grabs owns the search queue, every automatic and Manual decision, Grabs and their failures. [ADR 0025](../../docs/adr/0025-every-search-joins-one-keyed-queue-that-drains-within-each-indexers-limit.md) is why the queue has this shape. Read it before changing the queue, dispatch, a run's decision or failures. The `one-writer` lint keeps each queue write, failure rule and decision in its owning file.

## Hazards

- Owners below grabs ask through `searches.Queue` inside their own Write. grabs' `Queue` (`seam.go`) writes nudge rows and nothing else. Read no cell and call no Facet there, because the caller's Write is still open.
- Room for a query is indexers' answer from `Reserve`, in the dispatch Write. grabs never counts in-flight queries or limit slots.
- Fence any new Write that reserves a query or makes a Grab with `fence`, which refuses with `ErrReconciling` while a restored Controller is Reconciling.
- A Code that searches again at once must change what the next search can grab, or it grabs the same Release again.
- `TestEveryTriggerHasARule`, `TestTriggersMatchTheCheck`, `TestLanesMatchTheCheck` and `TestEveryCodeHasAFailureRule` fail until a new trigger, lane or Code has every part.

## Gotchas

- A schema change goes in its own PR.
- Storage panics on a Read inside a Write. Read Backlog search's interval and other settings before you open the Write, as `enqueue` callers do.
- The drain always opens its Write. A Read first misses nudges from a caller's Write that hasn't committed.
- Finished runs prune earlier runs of their group, so tests never count runs. Wait for a new run id with `worldtest.API.Searched`, or read `grabstest.World.Queue(t)`.
- Under `synctest`, `time.Now` starts in 2000. Code that compares with today's date reads `Config.Today`, and test configs set `Today: time.Now`.
- A test that wants one failed Grab without a search again sets `search.stopCount` to 1.
