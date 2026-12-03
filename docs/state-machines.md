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
| `swapped` | The live files are the restored ones. library.db opens with no Backup before a migration. | The restore's Write commits, stamped with the record's id so it never runs twice: `written`. An automatic rollback's Write records the update run instead, and starts no Reconciling. |
| `written` | Reconciling has begun, the new key is in on a new machine, credentials are carried over in place, and sessions and Health items are gone. | The `.pre-restore` files are deleted, then the record. The Node runs as the restored Controller. |

Wipe and join uses the same record with one stage, `deleting`, written after its `superseded` Backup is listed. The resume deletes library.db, library.key, `backup.key` and `backups.json`, then joins with the record's Join Code.

## Update run

An update crosses a restart, so its state is the `update` op of `lifecycle.json` in the data dir. `internal/lifecycle` owns the planned transitions (`lifecycle.UpdateStep`) and `internal/updates` owns what a start does with the record it finds (`updates.Decide`). The record exists from Finishing jobs to the pass, and while it exists no restore, Handover, claim or join starts (`lifecycle_busy`). The Controller and each Worker run the same stages. Only the Controller, which holds library.db, takes the `update` Backup.

| Stage | Enters when | Leaves when |
|---|---|---|
| none | Preflight checks the space the staged files and the Backup need. Staging fetches each missing file into the cache, which renames a file in only once its SHA-256 matches, and copies each changed file into `.update-<v>` beside the program. Nothing holds a lock or writes a record. | The run holds the update gate, then `Begin` writes the record: `quiescing`. A start that finds no record deletes the `.update-<v>` folders, and moves each `.old` and `.new` file beside the program into the cache when a cached manifest lists its hash, else deletes it. |
| `quiescing` | Finishing jobs. Every start site reads `Updating` (see [The start gate](#the-start-gate)), and the run waits for the running jobs for up to `timings.updates.quiesce`, then puts the running Conversions back. A manual rollback writes the cached old files as `.old` and stages its Backup here. | The Node stops to swap: `swapping`. Cancel, or a start that finds the record here, ends the record and deletes the staging folder, or a manual rollback's `.old` copies. A manual rollback takes the `before-restore` Backup and becomes a `RolledBack` restore. |
| `swapping` | Every subsystem stopped, with the data dir lock still held. Each `.old` and `.new` file beside a planned move is deleted, then the record lists every move. Each move is marked done after it runs: tools first, the trampoline, then `slipstream`. | Every move is done: `swapped`. A start that finds the record here puts back every move in reverse, ends the record and runs the From binary. |
| `swapped` | The program folder holds To's files. The successor starts as the supervising parent's child, or in place under systemd. | To counts its first attempt: `trial`. The child exits before that: a `RolledBack` restore with reason `not_started`. |
| `trial` | To counts the attempt before anything opens. The Controller takes the `update` Backup through its own unmigrated open and writes its name into the record, then opens library.db, which migrates. The clock, `timings.updates.trial`, starts when that open returns. | Ready: `state.json` records the pass, the run's Write records Update installed, and the record ends. A failed attempt within `trial_attempts`: `trial` again at the next start. A stop request, during the Backup too: the Node exits 0, the record stays, and the next start resumes the trial. The attempts run out, or the Backup fails on its own: a `RolledBack` restore. |

A start error inside a trial that would exit 5 or 6 exits 8, so it counts as one failed attempt and systemd still restarts it. A stop request exits 0, so neither systemd's `Restart=on-failure` nor a supervising parent starts the child again.

### What a start does with the record

Every start runs `updates.Decide` before `startTorrent`, Storage and Converting open. The first row that matches wins. "Self" is this binary's version. A start that ends on another version starts the binary at the program path, which is `$APPIMAGE` for an AppImage.

| Record | Self | Step | What the start does | Then |
|---|---|---|---|---|
| none | | `Clean` | Deletes what staging and passes left, as the none row above says. | Opens as usual. |
| `update` at `quiescing` | any | `EndRun` | Ends the record, and deletes the staging folder or a manual rollback's `.old` copies. | Opens as usual. |
| `update` at `swapping` | any | `Undo` | Puts back every move in reverse, then ends the record. | Starts the program path unless self is From. |
| `update` at `swapped` or `trial` | From | `Forward` | Applies every move, each finding itself done or finishing. | Starts the program path. |
| `update` at `swapped` or `trial` | neither | `Abandon` | Ends the record, and deletes the `.old` files and the staging folder. | Opens as itself. Update installed is recorded if self is newer. |
| `update` at `swapped` or `trial` | To, and `state.json` passed this run | `Passed` | Holds the gate. | Finishes the pass once ready. |
| `update` at `trial` | To, out of attempts | `Rollback` | With library.db and a Backup named, stages the Backup. Advances to a `RolledBack` restore with reason `trial_failed`, then puts back. | Starts the program path. |
| `update` at `swapped` or `trial` | To | `TrialStart` | Counts the attempt, sets `trial` and holds the gate. | Opens, taking the `update` Backup first on the Controller. |
| `restore` with `RolledBack`, put-backs left or self isn't `RolledBack.To` | any | `PutBackLeft` | Puts back the moves not done. | Starts the program path unless self is `RolledBack.To`. |
| `restore` with `RolledBack` and a Backup | `RolledBack.To` | `FinishRestore` | The restore stages below. A manual rollback clears `state.json`'s previous version. | Opens as usual. |
| `restore` with `RolledBack` and no Backup | `RolledBack.To` | `FinishFiles` | On the Controller, one Write records the run over the untouched library. On a Worker, `state.json` records the failure. Ends the record. | Opens as usual. |
| any other `restore`, or `wipe` | | `Other` | The restore stages below, or Wipe and join. | |

### The planned transitions

`lifecycle.UpdateStep` is this table, and every planned write asks it first, so a stage written by hand fails at once. `Begin` writes `quiescing`, and nothing else starts a record.

| From | On | To |
|---|---|---|
| `quiescing` | `canceled` | the record ends |
| `quiescing` | `quiesced` | `swapping` |
| `quiescing` | `rolls-back` | a `RolledBack` restore, for a manual rollback |
| `swapping` | `moved` | `swapping` |
| `swapping` | `all-moved` | `swapped` |
| `swapped` | `started` | `trial` |
| `swapped` | `rolls-back` | a `RolledBack` restore, for `not_started` |
| `trial` | `started` | `trial` |
| `trial` | `passed` | the record ends |
| `trial` | `rolls-back` | a `RolledBack` restore, for `trial_failed` or `backup_failed` |

### Rollback paths

Every rollback replaces the `update` record with a `restore` at `staged` that carries a `RolledBack` block, in one `lifecycle.Advance`. The block names the version to return to, the put-backs and the reason. Only `RolledBack.To` opens library.db.

| Reason | Who writes the restore | Backup restored | Then |
|---|---|---|---|
| `trial_failed` | To's start, once `trial_attempts` attempts failed | The `update` Backup, staged without a safety Backup of the library that failed. None when no attempt reached the Backup, since nothing migrated. | From finishes the restore with no Reconciling. Its Write records the run and skips the version for automatic installs. |
| `backup_failed` | To's start, when the `update` Backup fails with exit 7 | None. Nothing migrated. | From's Write records the run and, for a full Backups folder, the shortfall. The next Maintenance window tries again. |
| `not_started` | The supervising parent, when the child exits before its first attempt | None. | As `backup_failed`, with no shortfall. A Worker reports `SWAP_FAILED`. |
| `admin`, from the dashboard | The Controller's update loop, after Finishing jobs and the `before-restore` Backup | The `update` Backup of the run it returns from. | To's start puts back the files and starts From, which finishes the restore in Reconciling, replaces the API key and signs everyone out. Its Write skips the version and records no Update failed. |
| `admin`, from `slipstream update rollback` on a stopped Controller | The host command, which runs the dashboard's steps with nothing to quiesce and then puts back the files itself | As from the dashboard. | The next start is From, which finishes the restore as from the dashboard. |

On the Controller, after `trial_failed`, `backup_failed` and `not_started`, the From binary records Update failed once its restore finishes, once per version and reason. A start that finds the restore with put-backs left finishes them first (`PutBackLeft`), so a crash at any point of a rollback resumes on one version.

## Handover

A Handover crosses restarts on two machines, so its state is the `handover` op of `lifecycle.json` on each disk. home, the Controller that gives the library, keeps a Sender record, and nas, the paired Node that takes it, keeps a Receiver record. `internal/lifecycle` owns the planned transitions (`lifecycle.SendStep` and `lifecycle.ReceiveStep`), and `internal/handover` owns what a start does with the record (`handover.StartOf`) and the runners that move it (ADR 0036). Every planned write asks the tables first, and a pair they lack is an error. While either record exists, no update, restore, claim or join starts on that machine (`lifecycle_busy`). Every message between the two carries the change's id, and each runner reads its record under its mutex first, so a late message can't move a record it doesn't name.

### The Sender table

The API writes `pausing` and restarts home. A `restarted` row is what a start does with the record it finds.

| From | On | To | Then |
|---|---|---|---|
| `pausing` | `restarted` | `freezing` | |
| `pausing` | `canceled` | `aborted` | restart |
| `freezing` | `snapshotted`, the `before-handover` Backup is verified | `shipping` | |
| `freezing` | `failed` or `canceled` | `aborted` | restart |
| `freezing` | `restarted` | `aborted` | |
| `shipping` | `staged`, nas answered Staged | `committed`, with the signed notice and the Workers still to follow | |
| `shipping` | `failed` or `canceled` | `aborted` | restart |
| `shipping` | `restarted` | `aborted` | |
| `committed` | `restarted` | `committed` | |
| `committed` | `swapped`, nas called Swapped or Status answered Swapped | `stepping-down` | restart |
| `committed` | `took-over`, Status answered TookOver or nas's Following named the id | `stepping-down` | restart |
| `committed` | `abandon`, the Admin made home the Controller again | `abandoned` | restart |
| `stepping-down` | `restarted` | the record ends, after the resume's file steps | |
| `aborted` | `restarted` | `aborted` | |
| `aborted` | `announced`, "Controller change didn't finish" is recorded and stamped | the record ends | |
| `abandoned` | `restarted` | `abandoned` | |
| `abandoned` | `announced` | the record ends | |

`failed` is a Backup that failed, a stall of `timings.handover.stall`, nas refusing the stream or restarting during it, or a staged library that failed nas's checks. The record keeps the reason. A restart at `freezing` or `shipping` is an abort by construction, because the one-time passphrase dies with the process. After `committed`, Cancel answers 409 `handover_committed`.

### The Receiver table

nas's `ShipBegin` handler writes `receiving` once its checks pass.

| From | On | To | Then |
|---|---|---|---|
| `receiving` | `stream-checked`, the staged library passed its checks | `staged` | answers Staged |
| `receiving` | `stream-failed`, `sender-controls` or `restarted` | the record ends, after the staged files are deleted | |
| `staged` | `committed`, Commit with a notice that verifies under home's key | `swapping` | restart |
| `staged` | `sender-controls` | the record ends, after the staged files are deleted | |
| `staged` | `restarted` | `staged` | |
| `swapping` | `restarted` | `swapping` | |
| `swapping` | `written`, the Handover Write committed | `swapped` | |
| `swapping` or `swapped` | `take-over`, the Admin made nas the Controller now | `going` | restart |
| `swapping` or `swapped` | `sender-controls` | `swapping-back` | restart |
| `swapped` | `restarted` | `swapped` | |
| `swapped` | `go`, from Swapped's answer or from home as a Worker | `going` | restart |
| `going` | `restarted` | the record ends, after the aside pairing.json is deleted | |
| `swapping-back` | `restarted` | the record ends, after the resume's file steps | |

`sender-controls` is the Discard push, the Abandoned push, a `Controls` answer to Status or Swapped, or a Removed refusal from home. The Handover Write runs once, stamped by `nodes_generation.handover_id`. It raises the Controller generation, fills `nodes_following`, withdraws unused Join Codes, clears nas's own dial rows, sets `nodes.timeZone` when the Admin answered the dialog's Time zone question, and resets every Media Server fallback.

### What a start does with the record

Every start runs `handover.StartOf` on the record it finds, applies the `restarted` row, and runs the row's file steps in the resume, before library.db opens. Each file step reads what exists, so a crash repeats it. A paused half trusts only the peer's key and runs a holder on `role.Detached`, so torrents seed and nothing is applied or acked.

| Record | File steps in the resume | Half | Runner |
|---|---|---|---|
| Sender at `pausing` | none | paused | the Sender takes the Backup and ships it |
| Sender at `freezing` or `shipping` | none | Controller | the release sends Discard, or Abandoned after an Abandon, once, records "Controller change didn't finish" and ends the record |
| Sender at `committed` | none | paused | the Sender resends Commit and asks Status at each session with nas |
| Sender at `stepping-down` | pairing.json naming nas, then library.db, library.key, `backup.key`, `backups.json`, the snapshot and the artwork folder are deleted, then the record ends | Worker | none. The Worker sends Go at each session with nas until it answers. |
| Sender at `aborted` or `abandoned` | none | Controller | the release, as above |
| Receiver at `receiving` | the staged files are deleted, then the record ends | Worker, or by pairing.json when it is missing or removed | none |
| Receiver at `staged` | none, or with pairing.json missing or removed, the staged files are deleted and the record ends | Worker | the Receiver asks Status at each session with home |
| Receiver at `swapping` | the staged files swap in and pairing.json goes aside | paused | the Receiver runs the Handover Write once, then calls Swapped until home answers |
| Receiver at `swapped` | none | paused | the Receiver calls Swapped and asks Status |
| Receiver at `going` | the aside pairing.json is deleted, then the record ends | Controller | none |
| Receiver at `swapping-back` | the swapped-in library and keys are deleted, pairing.json comes back, the staged files are deleted, then the record ends | Worker | none |

Every Worker start also deletes the certificate and artwork rows in local.db. `handover.CrashPoints` lists every file step and every row, and the simulation's crash test runs each one on both machines.

### Status answers

`HandoverPeerService.Status` answers from `handover.StatusOf`, on both paused halves and on every running Controller. Each answer moves only one way for an id, from `Wait` to `Controls` and from `Swapped` to `TookOver`, so a late answer says nothing a fresh one wouldn't.

| The callee has | Answer | The caller does |
|---|---|---|
| a Sender record of the id at `pausing` to `committed` | `Wait` | nas at `staged` keeps its files |
| a Sender record of the id at `aborted` or `abandoned` | `Controls` | nas deletes its staged files, or swaps back from `swapping` or `swapped` |
| a Receiver record of the id at `swapping` or `swapped` | `Swapped` | home at `committed` steps down |
| a running Controller stamped with the id and `changed` | `TookOver` | home at `committed` steps down |
| a running Controller with any other stamp and no live record of the id | `Controls` | nas deletes its staged files or swaps back |

home as a Worker serves no `HandoverPeerService`, so nas at `swapped` gets no answer from it and keeps waiting for Go.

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

## Certificate

One row in the Controller's local.db, `certificates_state`, owned by `internal/certificates` ([ADR 0035](adr/0035-the-controller-ends-relayed-tls-with-its-own-certificate-and-a-relay-move-keeps-both-relays-forwarding.md)). It holds the served certificate, or none, and the last attempt. The Certificate renewal task's unit is its only writer. Each run reads the record, the settings in library.db and the facts (the CA's directory, a fresh ARI window, the files, and whether the name reaches the Relay Node), `Plan` picks one step, the step runs, and `Apply` writes its outcome in one Write. Applying an outcome twice gives the same record as applying it once, so a crash after the step repeats nothing. After each commit the TLS end serves the record's certificate.

`Plan` is this table, and the first row that holds wins.

| Record and facts | Step |
|---|---|
| No certificate name is set. | Nothing. |
| The attempt is `Failed` and its retry time hasn't come. | Wait until then. |
| The attempt is `Failed` with no retry time. | Wait until the name or the source changes. |
| The source is the Admin's own files. | Read the files. |
| An ACME source whose directory lists terms the Admin hasn't accepted. | Wait for the terms. |
| The name doesn't reach the Relay Node, its 443 listener or its forward, another address answers for it, or a CAA record leaves the CA out. | Wait for the name. |
| No certificate is served for the name, it expired, or another source made it. | Order. |
| The ARI window has started, or less than "Renew when less than this much of its lifetime is left" remains. | Order, replacing the served certificate. |
| Anything else. | Nothing. |

The attempt moves by `Apply`. An issued certificate replaces the served one, which is `Apply`'s only write of it. A failure keeps the served certificate.

| Attempt | Enters when | Leaves when |
|---|---|---|
| `Idle` | A certificate is issued, or the name or source changes while `Failed`. Reading an ARI window keeps the attempt and stores the window. | The CA requires new terms: `AwaitingTerms`. An order, a validation or a file read fails: `Failed`. |
| `AwaitingTerms` | The CA refuses with a `userActionRequired` problem, which names the terms' URL. Accepting them in Remote access stores the acceptance in library.db and runs the unit. | A certificate is issued: `Idle`. A failure: `Failed`. |
| `Failed` | A step fails. The attempt keeps the cause and a retry time a quarter hour on, or the CA's Retry-After when that is later, so a name spends at most four failed validations an hour. A CA that offers no tls-alpn-01 gets no retry time. | A certificate is issued: `Idle`. The name or source changes: `Idle`. The CA requires new terms: `AwaitingTerms`. |

`StageOf` is the one reading of the record that Health, the API, the dialog and the Tasks page share. It is derived, never stored, and the first row that holds wins.

| Stage | Reads when |
|---|---|
| `None` | No certificate name is set. |
| `Expired` | The served certificate is for the name and has expired. |
| `FailedStage` | The attempt is `Failed`. |
| `PendingTerms` | The attempt is `AwaitingTerms` and the Admin hasn't accepted those terms. |
| `Renewing` | A certificate for the name is valid, and a run is in progress or another source made it. |
| `Valid` | A certificate for the name is valid. |
| `WaitingForName` | An ACME source, and the name doesn't reach the Relay Node yet. |
| `Ordering` | Anything else. |

## Relay move

One library row, `relaying_served`, owned by the mover in `internal/relaying` (ADR 0035). It names the Node that DNS points at for the relayed names, and only the mover writes it. `relaying.AssignmentOf` reads it with the nodes board in one read: the holder is the Node that has Relaying, and a move is pending exactly while the row names another Node. The row is in library.db, so a restart or a restore keeps it.

| State | Enters when | Leaves when |
|---|---|---|
| empty | No Node has held Relaying yet, or a pending move ended with no holder. No relay forwards anything. | A Node has Relaying. The mover writes it: served by the holder. |
| served by the holder | The mover wrote the holder into an empty row, or a pending move ended. The holder forwards the table its Relaying intent lists. | One SetRoles moves Relaying to another Node: pending. Relaying is unticked with no other holder: pending with no holder. |
| pending | Relaying moved. The Node the row names counts one unit of Relaying work, so it is Draining from the SetRoles commit. Both relays get the same table, every target accepts Forwards from both, and Plex lists both relays' URLs. | `relaying.Settle`, run on each nodes change and every `timings.relaying.dns_recheck`, ends it with the first reason that holds: no Node has Relaying (the row empties), the old relay left the board, the Admin chose Stop the old relay (Write off for Relaying), the old relay is Offline or Lapsed, or every relayed name looked up from the new relay names only the new relay and plex.tv lists the new relay's URL for every relayed Plex server. Reconnecting never ends it. The row then names the holder, or empties. |

When a move ends, the old relay's Relaying work reads none, and its `Release` closes its listeners, waits up to `timings.relaying.drain` for open connections and closes the rest. SlipStream then removes from Plex only the old relay's URLs that it added. While a move waits on plex.tv, the mover reruns the relayed Plex units every `timings.relaying.plex_recheck`.
