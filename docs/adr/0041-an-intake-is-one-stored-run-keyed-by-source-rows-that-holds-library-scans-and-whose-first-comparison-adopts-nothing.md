# An Intake is one stored run keyed by source rows, holds Library scans until it runs or is skipped, and the first comparison of each root after it adopts nothing

An Intake is one stored run keyed by source rows. It writes no History for what it brings in, holds Library scans until it runs or is skipped, and the first comparison of each root after it adopts nothing and starts no automatic search. This records how S54 (Import engine and import from v1) built bringing in a SlipStream v1 database from first setup. It builds on ADR 0001, ADR 0020, ADR 0027 and ADR 0033. Decided in [S54 (Import engine and import from v1)](https://github.com/jatassi/SlipStream/issues/179) and its build design.

- **The snapshot is the only copy of the source's data.** The Node copies the file read-only with `VACUUM INTO` into SlipStream's data folder, and `intake` re-reads that copy into a neutral source snapshot whenever it plans or writes. Nothing from the source is stored elsewhere, and no secret enters an `intake_*` table: execute reads each one from the snapshot. The snapshot is deleted when its run is refused, discarded or `brought-in`.
- **A pure Plan turns the snapshot and the Admin's mappings into rows.** `intake_row` keeps one row per source row, keyed by `(run_id, kind, source_id)`, with its outcome (`bring`, `stay`, `have`), its reason, the folder of a Work and, once written, its `target_id`. Every source row ends as exactly one of these.
- **All translation lives in `intake` and the Content Type parts.** `intake` reads the tables that name no Content Type. Each Content Type's part, an `intake.Facet` in its `contenttype.Library`, reads its own tables, keys and settings into neutral rows, so the core names no kind (ADR 0001). Owners export in-Tx writes that take SlipStream types and know nothing of v1.
- **Execute is one stored run that every Controller start resumes**, as ADR 0033's update is. The Write that moves the run to `bringing-in` reads the jobs gate, and the Intake is a jobs owner of kind `intake`. Each batch's Write sets its rows' `target_id`, so a resume starts at the first row without one and writes each row once. A batch whose Write fails is written one row per Write, and a row whose own Write fails stays behind with the error as its reason.
- **A brought-in Account gets notices only in its list until it first signs in.** It may have no email or PIN until an Admin adds an email and sends a Reset link, so its Member notices reach no built-in Email or Member connection before then.
- **It writes no History for what it brings in.** Adds go in with `Announce` off and v1's added date, Accounts and Requests carry v1's dates, and a brought-in approved Request whose Delayed time has passed gets `delayed_at` with no entry. Later Ready to watch and Delayed stamps of a brought-in Request are quiet (`About.Quiet` with no readers) when every file filling them came in through a Library scan, which here means it has no grab id and is not derived by a Conversion.
- **Library scans wait for the step.** While first setup is open, the step is todo and no run is `brought-in`, `imports` reads the hold through a port: the first scans start nothing and every other Library scan unit ends Skipped. `imports` wakes on `firstrun.changed` and `intake.changed` through `imports.Config` events, so a Skip, a Finish or `brought-in` ends the hold. `firstrun.Step.Leave` runs in Finish's and Skip's Write: it refuses `bringing_in` and discards an earlier run.
- **The first comparison of each root adopts nothing and starts no automatic search.** The last Write of execute writes `intake_root` for every root. A root is carried-only until a comparison of it that started after `from_at` finishes, and `intake_root.compared_at` is set through the `imports` port in `recordScan`'s Write. A carried-only comparison joins a folder to the Work whose recorded folder it is, by the on-disk spelling the Node's `Locate` stored, before tags and titles, and leaves every folder it is sure of that matches no Work in Pending imports as `not_brought_in`. `grabs` unqueues a waiting Work's queued searches for every trigger but Search and SearchAll, and RSS claims read the same port, since RSS bypasses the queue.

Decisions taken in the build beyond the spec:

- `works.Prepare` gains a purpose, so the Intake reads no ratings provider. Each Work batch publishes `works.type-changed` once, and the add carries its added date.
- `Imports.ScanAll`, unused and kept for this spec, is deleted.
- A download client whose name is taken gets " (2)", as notification connections do.

## Considered Options

- **Each owner reads, plans and writes its own source rows.** Rejected. The one-outcome-per-row rule would spread over eight packages, and S55 (Import from Radarr and Sonarr) would touch every one of them.
- **Storing the source's rows in `intake_row`.** Rejected. A second copy of the snapshot would have to be kept equal to it and would hold secrets.
- **Writing History for each Work, Account and Request brought in.** Rejected. Thousands of entries would bury what happened since, and every Member connection would announce a Request that was ready months ago.
- **Letting the roots step scan at once.** Rejected. The scan adds the folders it's sure of with default monitoring and Profile, which hides the step and gives those Works the wrong Profile.
- **A comparison start time kept by `imports`.** Rejected. `imports` keeps none, so `intake_root.compared_at` holds the fact through a port instead.

## Consequences

- A root whose Node is offline stays carried-only until it is back, and its brought-in Works search only when the Admin starts a search.
- A folder v1 never listed waits in Pending imports on every root, even one v1 never used, with its sure candidate as the suggestion, so Add is one click.
- S55 (Import from Radarr and Sonarr) adds a reader and a part per Content Type. The run, the rows, the holds and the first comparison stay as they are.
- A Request brought in never notifies for a file that was already on disk, and notifies as usual once a grab or a Conversion fills it.
