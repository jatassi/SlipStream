# State machines

This catalog lists the state machines that cross a Write, a restart or a Node boundary, with each state, what enters it and what leaves it. Each one names the code that owns it, which is the truth when this file and the code differ.

## Backup run

One Backup at a time, owned by `internal/backups` and recorded in the Backups index, `backups.json` in the data dir. An entry's `state` is one of four.

| State | Enters when | Leaves when |
|---|---|---|
| `taking` | A run starts: the scheduled Backup, Back up now, `slipstream backup`, the Backup before a migration or a newer version, before a restore, Replace passphrase, or Wipe and join's `superseded` Backup. The entry is listed before its file exists. | The archive is written, read back and its entries hashed again, then renamed in: `verified`. Any step fails: `failed`. A crash leaves it `taking`, and the next start or run checks its file and makes it `verified`, or drops it when only a `.part` is left. |
| `verified` | The read-back check passed and the file is in the Backups folder. Only now does retention prune, and only now is a copy queued to each destination. | Retention prunes it, or an Admin deletes it: `deleting`. The newest verified Backup is never pruned and refuses a delete. |
| `failed` | A step of the run failed. The entry keeps the cause in words, and Health warns, then errs once no verified Backup is recent. | The next run removes it. It counts for nothing. |
| `deleting` | Pruned or deleted. | Its local file is gone and each destination reported its copy deleted. The entry leaves the index. |

Each verified Backup has one copy per destination, with its own state.

| Copy state | Enters when | Leaves when |
|---|---|---|
| `waiting` | The Backup passed, or the destination was added, or a check found the copy missing or changed, or the library doesn't know the copy's Transfer. | A Low Transfer starts: `copying`. A Low Transfer starts only when no Normal Transfer waits on that Node pair, and runs as Normal once it has waited "Let a copy wait for downloads for up to". While Reconciling no Transfer dispatches. |
| `copying` | Its Transfer exists. | The Transfer finishes: `copied`. It fails: `failed`. |
| `copied` | The destination renamed the file in. Every "Check each destination's newest copy every", the Controller compares the destination's keyed BLAKE3 with its own. | A mismatch: `failed`, queued again as `waiting`. |
| `failed` | The Transfer or the check failed. Health warns for that destination. | The next destination run queues it again: `waiting`. |

## Restore stages

A restore crosses a restart, so its state is `lifecycle.json` in the data dir, owned by `internal/lifecycle` and resumed by the Node before library.db opens. The record exists only from the confirm step to the end of the restore's Write, and while it exists no other lifecycle operation starts (`lifecycle_busy`).

| Stage | Enters when | Leaves when |
|---|---|---|
| none | Staging: the archive streams to a `.part`, the passphrase opens it into the `.restore` files, `Inspect` refuses a newer schema, and except for a rollback the staged library migrates so the summary reads its Controller and Nodes. Nothing live is written. | The Admin confirms, on a new machine only with the old Controller off. In place, the `before-restore` Backup is taken into the kept index. The record is written and the Node restarts: `staged`. Cancelling deletes the `.restore` files. |
| `staged` | Every `.restore` file is synced and nothing live has changed. | At the next start, each live file with a `.restore` file renames aside to `.pre-restore`, and the `.restore` file renames in. The renames aren't stages: the plan is read from the files, so a crash between two renames resumes with the renames left. Then `swapped`. |
| `swapped` | The live files are the restored ones. library.db opens with no Backup before a migration. | The restore's Write commits, stamped with the record's id so it never runs twice: `written`. An automatic rollback skips the Write. |
| `written` | Reconciling has begun, the new key is in on a new machine, credentials are carried over in place, and sessions and Health items are gone. | The `.pre-restore` files are deleted, then the record. The Node runs as the restored Controller. |

Wipe and join uses the same record with one stage, `deleting`, written after its `superseded` Backup is listed. The resume deletes library.db, library.key, `backup.key` and `backups.json`, then joins with the record's Join Code.

## Reconciling

One row in library.db, `reconciling_state`, owned by `internal/reconciling`. `reconciling.State` answers `none`, `reconciling` or `superseded`, and every gate reads it in the snapshot of the Write it guards, so it holds across a restart.

| State | Enters when | Leaves when |
|---|---|---|
| none | No `reconciling_state` row and no fence. | A restore's Write inserts the row and one `reconciling_node` row per Node: `reconciling`. |
| `reconciling` | Searches, removals, renames, Transfers, Imports, the disk queue and Holds wait. Each Node keeps every torrent. Backups run and their copies wait. | One Write, once the re-home step is saved (on a new machine), every Node row is adopted or continued without, and every root has finished a scan since the start or was continued without. Finish now continues without everything left. The Write deletes the row, decides Grabs at fetching and publishes `reconciling.changed`: none. |

While `reconciling`, each Node's row moves through three states.

| Node row | Enters when | Leaves when |
|---|---|---|
| waiting | The restore's Write. The Node's intent carries `keep_all`. | The Node's last Holdings page is adopted: adopted. The Admin presses Continue without: continued without. |
| adopted | Adoption sets `adopted_at` and drops `keep_all`. | Reconciling ends. |
| continued without | Continue without or Finish now sets `continued_without_at`. The Node keeps `keep_all` until it reports. | Its Holdings are adopted later, or Reconciling ends. |

The review list, `reconciling_torrent`, outlives Reconciling: each row leaves by Re-add, Forget, or the Node reporting the hash.

### The start gate

`jobs.Gate` answers why a start waits: `Reconciling` (or Superseded), then `Updating`, which is this Node's own update hold, from the read of its update record at start, or the run's hold before it writes one, to the pass, the run's end or Cancel. Each start site reads it in the Write it guards. The Controller has two gates: the wide one over `reconciling.Blocked`, and the narrow one over Reconciling alone, for Transfers. A lift publishes `jobs.changed`, and every loop that waited runs again.

| Site | Under Reconciling | Under Updating |
|---|---|---|
| Grabs: dispatch, a run's decision, a wait's end, an RSS pass, a Manual search and its grab | Refused, as below | Refused; queued searches stay queued |
| Imports: the pass | No Import is due | No Import is due |
| Moves: a start | Refused | Refused |
| Moves: a step | Halts | Runs, so the Move finishes |
| Transfers: the judge (narrow) | Holds every candidate, the active one too | Holds only the candidates not active |
| Conversions: placement and a test ask | As today; the pass skips | Neither starts; running ones go on |
| Subtitles: the search drain and the search task | Refused | Refused |
| Tasks: each unit | `Pauses` tasks skip | Every unit skips and runs again on `jobs.changed` |
| A Worker's `MayStart` | | False during its own trial |

A start refused for Updating answers the problem `updating` (409). The Reconciling-only sites never wait for an update: a Grab's vanish, sending a Grab to another client, a cancel's removal, the Blocklist, a release fault, renames, deletes with files, Later scans, Requests stamps, and a download client's pause, resume and remove.

## Keeping

A Node whose Holdings wait to be adopted reads `keeping` for the Downloading Role on the Nodes page, owned by the role board in `internal/nodes`. It replaces `draining` for that Node, so nothing it holds is dropped.

| State | Enters when | Leaves when |
|---|---|---|
| `keeping` | A Node pairs, re-pairs, or is listed by a restore's Write, and its first Holdings aren't adopted yet. Its intent carries `keep_all`: its client discards, fetches and adds nothing. | Its Holdings are adopted in one Write. A Node whose Holdings listed torrents gains the Downloading Role in that Write and reads `holding`. A Node with none reads no state for Downloading. Outside a restore, a recorded torrent the Node lacks goes back into its intent. |

## Superseded

An old Controller's fence, the `nodes_fence` row, owned by `internal/nodes`. `reconciling.State` answers `superseded` for every state but `unproven`.

| State | Enters when | Leaves when |
|---|---|---|
| none | No row. | A Worker this Controller pins answers with `Superseded`. With a proof that opens under this Controller's fence secret: `proven`. Without one: `unproven`. An Admin presses Retire this Controller: `retired`. |
| `unproven` | Only a Nodes Health Error names the Worker. The Controller keeps running. | A later reply carries a proof: `proven`. The Admin presses Stop this Controller: `stopped`. |
| `proven`, `stopped`, `retired` | Every gate holds, the built-in client pauses every torrent, no new intent goes out, every page opens the Superseded page, and no History row or notification is recorded. | Resume this Controller clears the row and regenerates the fence secret, which stops every earlier proof: none. Wipe and join takes a `superseded` Backup and writes the Wipe record, and the Node starts again as a Worker of the new Controller, keeping its torrents. |

## Request decision

One column, `requests_request.decision`, owned by `internal/requests`. Stages are never stored (ADR 0020). Every change below is one Write that also records its History entry.

| Decision | Enters when | Leaves when |
|---|---|---|
| none | An Account asks. The create Write counts the Member's `auto` Requests this week, subtracts the Items that are Playable or that an active Request names, and inserts the row. | The same Write: `approved` as `library` when the Work is in the library and every Item left is already monitored, as `own` for an Admin's own Request, or as `auto` for a Member with auto-approve on and under their Request limit. Otherwise `pending`. |
| `pending` | A create that waits for an Admin, recorded as New Request. An `own` or `auto` approval that `library.ApproveIn` refused before writing also waits here, with `blocked` set to `type_off` or `no_root`. | An Admin's or the API key's Approve, or "Approve and search by hand": `approved` as `admin`, with `blocked` cleared. Deny with a reason of 1 to 200 characters: `denied`. An Admin's delete, or a cancel with no Watchers: the row goes. |
| `approved` | `library.ApproveIn` added the Work or monitored the picks in the same Write, or the Request is `library`, which adds nothing. | Only an Admin's delete. The stamps `available_at` and `delayed_at` are set on it once each, and never cleared. |
| `denied` | Deny. It adds nothing to the library, and the Member may ask again. | Only an Admin's delete. |

The requester can change under any decision, by one rule over current rows.

| Requester | Enters when | Leaves when |
|---|---|---|
| an Account | The create. Or a pass: a cancel of a Pending Request, or a Request whose requester is gone, passes to the earliest Watcher by `watched_at`, which removes their Watcher row, sets `passed_at` and records Request passed on. Following a Request with no requester makes the follower its requester in the follow Write. | The requester cancels a Pending Request. Or their Account is deleted, or a restore drops it, and the FK sets `account_id` to null. |
| none | The Account went. The settle loop applies the pass-on rule on `identity.accounts-changed`, at start and after a restore: a Request with a Watcher passes on, and a Pending one with none is deleted, recorded as Request deleted by SlipStream. | Someone follows it while it is active, and becomes its requester. An approved or denied Request with no Watcher stays, read as Former Member. |

## Request stage

Derived, never stored. `stage.Of` in `internal/requests/internal/stage` reads it from the decision, `available_at` and each requested Item's facts, and the settle loop serves it from its snapshot. The loop re-derives the Requests a change event touches, every Request at start, and the Requests whose Delayed time or release day comes due on its timer. Each requested Item reads the first row that holds.

| Item reads | When |
|---|---|
| Playable | It has a library file a Media Server can play, Kept files included. |
| Not released | Its release timing says it isn't out. |
| Processing | A Grab for it is importing, or it is converting. |
| Downloading | A Grab for it is fetching or downloading. |
| Searching | It is monitored and the Controller isn't Reconciling. |
| Idle | Anything else. |

| Request stage | Reads when |
|---|---|
| Pending, Denied | The decision is `pending` or `denied`. |
| Available | `available_at` is set. The loop stamps it, outside Reconciling, the first time every released requested Item is Playable and at least one is released, and records Request ready to watch. It never reverts. |
| Approved | Approved and not Available, and the Work left the library, or no requested Item is released yet (with the earliest release day), or the least advanced released, unplayable Item reads Idle. |
| Searching, Downloading, Processing | The least advanced reading among the released, unplayable Items, in that order. |

A series Request also reads one stage per top level a pick touches, by the same rules over that level's Items. Delayed is a flag beside the stage, on an approved Request that isn't Available, while some released, unplayable Item has passed "Mark a Request Delayed after" since approval or its release, holds a failed cell, or isn't monitored. The loop stamps `delayed_at` the first time it holds, outside Reconciling, and records Request Delayed once.
