# SlipStream v2 parity matrix

This matrix lists every user-observable SlipStream v1 feature and the v2 call on each. It is built from the v1 backend and UI inventories and the charting answers in [Chart SlipStream v2](https://github.com/jatassi/SlipStream/issues/2). The parity rule counts every feature a v1 user can see or use, working or half-built, plus every item v1's docs list as not started. A row leaves parity only as an exception, and an exception needs the maintainer's explicit yes recorded on its row. A spec PR sets the Covered by cell of each row it owns to that spec, and sets the Status cell when the feature ships.

## Legend

**ID.** A stable `P-###` number, sequential across the file and never reused.

**v1 path.** The route, file or package the inventory cites. A `-` means v1 has no code for it.

**v1 state.**

- `working` means the feature works in v1.
- `half-built` means v1 has part of it, stubs it, or stores a setting nothing reads.
- `not started` means v1's docs list it as not started, or v1 lacks it and a charting answer adds it.

**v2 disposition.**

- `kept` means v2 ships the behavior. The look may change under the UI redesign.
- `superseded by <v2 feature>` means a charting answer already names the v2 feature that replaces it.
- `out of scope` means the charting rules already exclude it.
- `excepted` means the maintainer explicitly agreed v2 drops it. The cell links the record of that yes.

An exception is written on its row only with the maintainer's explicit yes.

**Covered by.** For a `kept` or `superseded` row, the one spec issue under [Specs: SlipStream v2](https://github.com/jatassi/SlipStream/issues/125) that builds it. For an `excepted` or `out of scope` row, the record of that call, or `-` when the charting rules alone exclude it. Run `go run ./cmd/release lint -rule parity-owners` after editing this file.

**Status.**

- `planned` means a spec owns the row and it has not shipped.
- `shipped` means the feature is live in v2.
- `-` means v2 does not build the row (`excepted` or `out of scope`).

## App shell, dashboard and global search

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-001 | Wide shell with sidebar and header, phone shell with bottom tabs and push navigation | `web/src/components/layout/shell-layout.tsx`, `phone-shell.tsx` | working | kept | [Design system and app shell](https://github.com/jatassi/SlipStream/issues/136) | planned |
| P-002 | Sidebar nav built from enabled Content Types plus Discover, Settings and System groups | `web/src/components/layout/sidebar-nav-config.ts` | working | kept | [Design system and app shell](https://github.com/jatassi/SlipStream/issues/136) | planned |
| P-003 | Activity nav link shows a live download count and progress | `web/src/components/layout/downloads-nav-link.tsx` | working | kept; the fill is the combined progress of what is still downloading, so it steps back when a finished download leaves, as v1's did | [Built-in torrent client](https://github.com/jatassi/SlipStream/issues/153) | shipped |
| P-004 | Phone tab bar with Dashboard, Library, Activity badge, Search and More | `web/src/components/layout/tab-bar.tsx` | working | kept | [Design system and app shell](https://github.com/jatassi/SlipStream/issues/136) | planned |
| P-005 | Phone More page with Discover links, missing counts, settings, system and version footer | `web/src/routes/more/index.tsx` | working | kept | [Design system and app shell](https://github.com/jatassi/SlipStream/issues/136) | planned |
| P-006 | Header search box opens global search results | `web/src/components/search/search-bar.tsx` | working | kept | [Library, the add flow and the Work page](https://github.com/jatassi/SlipStream/issues/145) | planned |
| P-007 | Header running-tasks pill lists running scheduled tasks | `web/src/components/layout/header-running-tasks.tsx` | working | kept and merged with P-008 into one header control listing runs that last over 5 s, by the [maintainer's yes](https://github.com/jatassi/SlipStream/issues/116#issuecomment-6113592441) | [Scheduled tasks](https://github.com/jatassi/SlipStream/issues/138) | shipped |
| P-008 | Header activity indicator shows live progress of long jobs, each dismissible | `web/src/components/layout/header-activity-indicator.tsx`, `internal/progress/progress.go` | working | kept and merged with P-007 into one header control, by the [maintainer's yes](https://github.com/jatassi/SlipStream/issues/116#issuecomment-6113592441) | [Scheduled tasks](https://github.com/jatassi/SlipStream/issues/138) | shipped |
| P-009 | Header bell for in-app admin notifications, held client side with no history | `web/src/components/layout/header-notifications.tsx` | half-built | kept | [Notifications](https://github.com/jatassi/SlipStream/issues/162) | planned |
| P-010 | Restart action with confirm, server re-exec and countdown reload | `web/src/components/layout/use-session-actions.ts`, `POST /system/restart` | working | kept | [System settings and logs](https://github.com/jatassi/SlipStream/issues/139) | shipped |
| P-011 | Log out action with confirm | `web/src/components/layout/use-session-actions.ts` | working | kept | [Accounts, sign-in and Signup links](https://github.com/jatassi/SlipStream/issues/137) | planned |
| P-012 | Light, dark and system theme with no picker in the UI | `web/src/stores/ui.ts` | half-built | excepted, [maintainer's yes](https://github.com/jatassi/SlipStream/issues/94#issuecomment-6113143975) | - | - |
| P-013 | Toasts placed per shell | `web/src/components/layout/shell-layout.tsx` | working | kept | [Design system and app shell](https://github.com/jatassi/SlipStream/issues/136) | planned |
| P-014 | Document title tracks the route | `web/src/hooks/use-document-title.ts` | working | kept | [Design system and app shell](https://github.com/jatassi/SlipStream/issues/136) | planned |
| P-015 | Error boundary per route | `web/src/components/error-boundary.tsx` | working | kept | [Design system and app shell](https://github.com/jatassi/SlipStream/issues/136) | planned |
| P-016 | Phone affordances such as safe areas, collapsing large titles, 44 px targets and action sheets | `docs/admin-native-overhaul-spec.md`, `web/src/components/screen/screen.tsx` | working | kept | [Design system and app shell](https://github.com/jatassi/SlipStream/issues/136) | planned |
| P-017 | Logo and color palette, in progress on the roadmap | `docs/Remaining-features.md` | half-built | kept | [Design system and app shell](https://github.com/jatassi/SlipStream/issues/136) | planned |
| P-018 | Dashboard with Downloading, Health, Recent and Storage groups | `web/src/routes/index.tsx`, `web/src/components/dashboard/` | working | kept | [Home](https://github.com/jatassi/SlipStream/issues/164) | shipped |
| P-019 | Global search matches library movies and series instantly by title | `web/src/routes/search/use-search-page.ts` | working | kept | [Library, the add flow and the Work page](https://github.com/jatassi/SlipStream/issues/145) | planned |
| P-020 | Global search Add New section searches TMDB and links to the add flow or the library item | `web/src/routes/search/search-groups.tsx` | working | kept | [Library, the add flow and the Work page](https://github.com/jatassi/SlipStream/issues/145) | planned |

## Library

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-021 | Root folders per Content Type with path validation, free space and delete | `internal/library/rootfolder/service.go`, `web/src/routes/settings/media/root-folders.tsx` | working | kept, without v1's delete cascade: a root that holds files can't be deleted, and deleting one removes no Work or file | [Library roots](https://github.com/jatassi/SlipStream/issues/141) | shipped |
| P-022 | Default root folder per Content Type | `rootfolder/service.go (SetDefault)` | working | kept | [Library roots](https://github.com/jatassi/SlipStream/issues/141) | shipped |
| P-023 | Adding a root folder triggers a scan of it | `internal/api/routes.go (SetOnFolderCreated)` | working | kept; a new root's first Ready report scans it, and so does a finished re-home | [Library scan and file probe](https://github.com/jatassi/SlipStream/issues/147) | shipped |
| P-024 | Library scan parses files, matches metadata and creates movies and series | `internal/library/librarymanager/scanning.go`, `librarymanager/matching.go` | working | kept; only confident matches create Works, and the rest wait in Pending imports | [Library scan and file probe](https://github.com/jatassi/SlipStream/issues/147) | shipped |
| P-025 | Scan one folder or all folders on demand with status and cancel, API only | `/rootfolders/:id/scan`, `/scans` | working | kept | [Library scan and file probe](https://github.com/jatassi/SlipStream/issues/147) | shipped |
| P-026 | Vanished files flip the item to missing and raise a health alert | `librarymanager/scanning.go (VerifyFileExistence)` | working | kept | [Library scan and file probe](https://github.com/jatassi/SlipStream/issues/147) | shipped |
| P-027 | Server filesystem browser for picking folders across drives and volumes | `internal/filesystem/service.go`, `/filesystem/browse` | working | kept | [Library roots](https://github.com/jatassi/SlipStream/issues/141) | shipped |
| P-028 | Storage usage per volume holding root folders | `internal/filesystem/storage_service.go`, `/filesystem/storage` | working | kept | [Library roots](https://github.com/jatassi/SlipStream/issues/141) | shipped |
| P-029 | MediaInfo probe fills codec, HDR and channels when the mediainfo binary exists, with status shown | `internal/mediainfo/`, `media-info-status.tsx` | working | kept, as the bundled ffprobe filling codec, HDR, audio and subtitle tracks for every file | [Library scan and file probe](https://github.com/jatassi/SlipStream/issues/147) | shipped |
| P-030 | Six-state item status (unreleased, missing, downloading, failed, upgradable, available) with message | `internal/library/status/status.go` | working | kept, as one status vocabulary rolled up as unreleased, missing, downloading, failed, upgradable, met | [Library, the add flow and the Work page](https://github.com/jatassi/SlipStream/issues/145) | planned |
| P-031 | Unreleased items turn missing hourly from release and air dates | `internal/availability/service.go` | working | kept with a timer at the release or air date instead of hourly, by the [maintainer's yes](https://github.com/jatassi/SlipStream/issues/116#issuecomment-6113592441) | [Movies](https://github.com/jatassi/SlipStream/issues/144) | shipped |
| P-032 | Added By shows the portal user who requested an item | `internal/library/movies/movie.go` | working | kept | [Requests and approval](https://github.com/jatassi/SlipStream/issues/165) | shipped |
| P-033 | Library list grid or table view with poster sizes and a column chooser | `web/src/components/media/library-options.tsx` | working | kept | [Library, the add flow and the Work page](https://github.com/jatassi/SlipStream/issues/145) | planned |
| P-034 | Library sort options with list sections grouped by the sort field | `web/src/routes/movies/use-movie-list.ts`, `web/src/lib/grouping.ts` | working | kept | [Library, the add flow and the Work page](https://github.com/jatassi/SlipStream/issues/145) | planned |
| P-035 | Library status filters, plus Continuing and Ended for series | `web/src/routes/movies/movie-list-utils.ts`, `series-list-utils.ts` | working | kept. The Library filters by status, monitored, Profile, root and Needs you, and TV adds Continuing, Ended and Upcoming as its Production status field filter | [Library, the add flow and the Work page](https://github.com/jatassi/SlipStream/issues/145) | shipped |
| P-036 | Content Type switch at the top of the library when two or more are enabled | `web/src/components/media/library-screen.tsx` | working | kept | [TV](https://github.com/jatassi/SlipStream/issues/146) | shipped |
| P-037 | Per-row Search and Delete in table view | `web/src/lib/movie-columns.tsx`, `series-columns.tsx` | working | kept | [Automatic search, Backlog search and RSS sync](https://github.com/jatassi/SlipStream/issues/159) | shipped |
| P-038 | Refresh metadata for one item or the whole Content Type, including season and episode sync | `librarymanager/metadata_refresh.go`, `POST /movies/refresh`, `POST /series/refresh` | working | kept | [Movies](https://github.com/jatassi/SlipStream/issues/144) | shipped |
| P-039 | Bulk edit mode to monitor, unmonitor, set quality profile or delete with files | `web/src/components/media/library-edit-bar.tsx`, `PUT /movies/monitor` | working | kept | [Library, the add flow and the Work page](https://github.com/jatassi/SlipStream/issues/145) | planned |
| P-040 | Poster status pill and dot | `web/src/components/media/status-pill.tsx` | working | kept | [Library, the add flow and the Work page](https://github.com/jatassi/SlipStream/issues/145) | planned |
| P-041 | Add movie with root folder, profile, monitored and search on add, filling dates, rating and artwork | `internal/library/librarymanager/add.go`, `web/src/routes/movies/add.tsx` | working | kept | [Library, the add flow and the Work page](https://github.com/jatassi/SlipStream/issues/145) | planned |
| P-042 | Add series with monitor preset, search on add, season folder and include specials | `librarymanager/add.go`, `web/src/routes/series/add.tsx` | working | kept, with the monitoring preset, Include specials and Season folders. Search on add belongs to [Automatic search, Backlog search and RSS sync](https://github.com/jatassi/SlipStream/issues/159) | [TV](https://github.com/jatassi/SlipStream/issues/146) | shipped |
| P-043 | Add flow remembers last choices server side | `internal/preferences/`, `/preferences/addflow` | working | kept | [Library, the add flow and the Work page](https://github.com/jatassi/SlipStream/issues/145) | planned |
| P-044 | Default quality profile, download client and indexer per Content Type | `internal/defaults/`, `/defaults/:entityType/:mediaType` | working | kept for the default Profile, which shipped. Each Content Type has one, new Works take it, and Make default moves it. The default Download Client and Indexer are superseded by Indexer categories, which shipped with Indexers and Trackers, and Tracker routing, which shipped with Trackers and seeding goals | [Targets, Profiles and Editions](https://github.com/jatassi/SlipStream/issues/142) | shipped |
| P-045 | Movie detail hero with backdrop, logo, status, year, runtime, genres and IMDb rating | `web/src/routes/movies/$id.tsx`, `media-detail-hero.tsx` | working | kept | [Library, the add flow and the Work page](https://github.com/jatassi/SlipStream/issues/145) | planned |
| P-046 | Detail action row with monitor toggle, inline auto search states and manual search | `web/src/components/search/media-search-monitor-controls.tsx` | working | kept | [Automatic search, Backlog search and RSS sync](https://github.com/jatassi/SlipStream/issues/159) | shipped |
| P-047 | Detail menu to edit, refresh metadata or delete with optional file deletion | `web/src/components/media/media-detail-menu.tsx`, `/movies/:id` | working | kept | [Library, the add flow and the Work page](https://github.com/jatassi/SlipStream/issues/145) | planned |
| P-048 | Movie detail file list with media info, details group and cast strip | `web/src/routes/movies/movie-detail-groups.tsx`, `movie-detail-credits.tsx` | working | kept | [Library, the add flow and the Work page](https://github.com/jatassi/SlipStream/issues/145) | planned |
| P-049 | Series detail with episode status counts, production status, network and creator | `web/src/routes/series/series-detail-groups.tsx` | working | kept | [TV](https://github.com/jatassi/SlipStream/issues/146) | shipped |
| P-050 | Season list with per-season and per-episode monitor and search | `web/src/components/series/season-list.tsx` | working | kept. Each season and each episode has a Monitor switch and a Search. A season's Search sends one season query to each Indexer, then a query for each wanted episode that the season's Releases leave without a grabbable Release | [TV](https://github.com/jatassi/SlipStream/issues/146) | shipped |
| P-051 | Series monitoring presets (all, none, future, first, latest, existing, specials) with stats | `PUT /series/:id/monitor`, `internal/library/tv/series.go` | working | kept | [TV](https://github.com/jatassi/SlipStream/issues/146) | shipped |
| P-052 | File records carry quality, codecs, channels, dynamic range and resolution | `/movies/:id/files`, `/series/:id/episodes/:episodeId/files` | working | kept | [Library scan and file probe](https://github.com/jatassi/SlipStream/issues/147) | shipped |
| P-053 | Missing and Upgradable page per Content Type with inline search controls | `internal/missing/`, `web/src/routes/missing/index.tsx` | working | kept | [Automatic search, Backlog search and RSS sync](https://github.com/jatassi/SlipStream/issues/159) | shipped |

## Metadata

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-054 | TMDB provider for movie and series search, details, credits, ratings, logos and artwork | `internal/metadata/tmdb` | working | kept | [Movies](https://github.com/jatassi/SlipStream/issues/144) | shipped |
| P-055 | TVDB provider for series lookup and search fallback | `internal/metadata/tvdb` | working | kept | [TV](https://github.com/jatassi/SlipStream/issues/146) | shipped |
| P-056 | OMDb provider for IMDb, Rotten Tomatoes and Metacritic ratings and awards | `internal/metadata/omdb` | working | kept | [Movies](https://github.com/jatassi/SlipStream/issues/144) | shipped |
| P-057 | Extended detail with cast, crew, trailer, external ratings and per-episode IMDb ratings | `/metadata/movie/:id/extended`, `/metadata/series/:id/extended` | working | kept. TV fetches each episode's IMDb rating from OMDb and shows it in the episode's Details | [Library, the add flow and the Work page](https://github.com/jatassi/SlipStream/issues/145) | planned |
| P-058 | Digital, physical and theatrical release dates, content rating, studio and network logos | `internal/metadata/service.go`, `network_logo_store.go` | working | kept | [Movies](https://github.com/jatassi/SlipStream/issues/144) | shipped |
| P-059 | Artwork download and serving for poster, backdrop, logo and studio logo | `internal/metadata/artwork.go`, `/metadata/artwork/:type/:id/:artworkType` | working | kept | [Movies](https://github.com/jatassi/SlipStream/issues/144) | shipped |
| P-060 | Metadata response cache with clear on demand | `internal/metadata/cache.go`, `DELETE /metadata/cache` | working | kept | [Movies](https://github.com/jatassi/SlipStream/issues/144) | shipped |
| P-061 | Metadata provider status and connection tests | `GET /metadata/status` | working | kept | [Movies](https://github.com/jatassi/SlipStream/issues/144) | shipped |
| P-062 | TMDB search ordering toggle, API only | `POST /metadata/tmdb/search-ordering` | working | excepted, [maintainer's yes](https://github.com/jatassi/SlipStream/issues/3#issuecomment-5988347467) | - | - |
| P-063 | Metadata API keys bundled at build with config override | `internal/config`, `Makefile` | working | kept | [Movies](https://github.com/jatassi/SlipStream/issues/144) | shipped |

## Quality

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-064 | Quality profiles per Content Type with create, edit and delete | `internal/library/quality/service.go`, `/qualityprofiles`, `web/src/routes/settings/media/quality-profiles.tsx` | working | superseded by Profiles | [Targets, Profiles and Editions](https://github.com/jatassi/SlipStream/issues/142) | shipped |
| P-065 | Eighteen predefined qualities with cinema source opt-in | `internal/library/quality/profile.go` | working | kept | [Targets, Profiles and Editions](https://github.com/jatassi/SlipStream/issues/142) | shipped |
| P-066 | Cutoff, upgrades toggle, upgrade strategy and cutoff overrides strategy | `internal/library/quality/profile.go` | working | superseded by ordered qualities with strategy presets | [Targets, Profiles and Editions](https://github.com/jatassi/SlipStream/issues/142) | shipped |
| P-067 | Live upgrade strategy preview of allowed and blocked upgrades | `web/src/components/qualityprofiles/upgrade-strategy-preview.tsx` | working | superseded by a preview of the ordered qualities | [Targets, Profiles and Editions](https://github.com/jatassi/SlipStream/issues/142) | shipped |
| P-068 | Allow Auto-Approve flag for portal requests on a profile | `internal/library/quality/profile.go` | working | excepted, [maintainer's yes](https://github.com/jatassi/SlipStream/issues/88#issuecomment-6110902226) | [Requests portal under Editions and Targets](https://github.com/jatassi/SlipStream/issues/88) | - |
| P-069 | Attribute rules for HDR, video codec, audio codec and channels as required, preferred, acceptable or not allowed | `internal/library/quality/attributes.go` | working | superseded by Target hard filters and custom format scores. The hard filters shipped. An import and a Library scan judge a file by the video codec, HDR, audio codec and channels the probe reads, as of [Library scan and file probe](https://github.com/jatassi/SlipStream/issues/147). No title reads HDR, the audio codec or channels yet, so a filter on them passes every release. The scores arrive with [Release parsing and Custom Formats](https://github.com/jatassi/SlipStream/issues/148) | [Targets, Profiles and Editions](https://github.com/jatassi/SlipStream/issues/142) | planned |
| P-070 | Default Any profile created per Content Type | `internal/library/quality/service.go (EnsureDefaults)` | working | kept as the starter Target, 1080p, and a default Profile per Content Type, named after it and wanting any cut | [Targets, Profiles and Editions](https://github.com/jatassi/SlipStream/issues/142) | shipped |
| P-071 | Release scoring with a breakdown and fixed weights | `internal/indexer/scoring/scorer.go` | working | superseded by the ranking chain: the first Want a Release can fill, then tier, Revision and Custom Format score, then Indexer priority, freeleech, seeders and size as tiebreakers. Each search keeps every Release with its outcome and the step it lost at | [Release parsing and Custom Formats](https://github.com/jatassi/SlipStream/issues/148) | shipped |
| P-072 | Best release selection against profile, current file and upgrade rules | `internal/decisioning/selection.go` | working | kept | [Release parsing and Custom Formats](https://github.com/jatassi/SlipStream/issues/148) | shipped |
| P-073 | Custom Formats naming token and notification fields, always empty | `internal/import/renamer/tokens.go`, `internal/notification/types/types.go` | half-built | kept; each file's matched Custom Formats and include-when-renaming shipped in S23 (Release parsing and Custom Formats), and the `{Custom Formats}` token in S24 (Naming and renaming) | [Release parsing and Custom Formats](https://github.com/jatassi/SlipStream/issues/148) | shipped |

## Import and renaming

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-074 | Automatic import of completed downloads mapped back to the grabbed item | `internal/import/pipeline.go (ProcessCompletedDownload)` | working | kept | [Import pipeline](https://github.com/jatassi/SlipStream/issues/158) | shipped |
| P-075 | Periodic import scan of download folders that skips already imported files | `internal/scheduler/tasks/importscan.go`, `import/pipeline.go` | working | kept as completion events and client polling instead of a periodic scan, by the [maintainer's yes](https://github.com/jatassi/SlipStream/issues/116#issuecomment-6113592441) | [Import pipeline](https://github.com/jatassi/SlipStream/issues/158) | shipped |
| P-076 | Completion checks wait for stable size and archive extraction and skip stalled downloads | `internal/import/completion.go` | working | kept; the stable-size wait is [External Download Clients](https://github.com/jatassi/SlipStream/issues/155)' completion rule with its Import delay, and its stalled hold skips stalled downloads. SlipStream never extracts archives, so a download of only archives fails `no_video_file` | [Import pipeline](https://github.com/jatassi/SlipStream/issues/158) | shipped |
| P-077 | Hardlink placement with symlink and copy fallback, source kept for seeding | `internal/library/organizer/fileops.go (LinkOrCopy)` | working | kept, as hard link, then clone, then copy, with no clone on Windows | [Import pipeline](https://github.com/jatassi/SlipStream/issues/158) | shipped |
| P-078 | Upgrade on import replaces and deletes the older file | `internal/import/service.go (evaluateUpgradeEligibility)` | working | kept | [Import pipeline](https://github.com/jatassi/SlipStream/issues/158) | shipped |
| P-079 | Season pack import with per-file status, imported progressively | `internal/import/seasonpack.go` | working | kept | [Import pipeline](https://github.com/jatassi/SlipStream/issues/158) | shipped |
| P-080 | Multi-episode files map to several episodes | `internal/import/renamer/multiepisode.go` | working | kept | [Import pipeline](https://github.com/jatassi/SlipStream/issues/158) | shipped |
| P-081 | Import retry with backoff, failed status and health warning | `internal/import/retry.go` | working | kept; an import wait retries on the Import's backoff, a file that keeps failing reads Failed with Retry, and the wait shows in Needs you | [Import pipeline](https://github.com/jatassi/SlipStream/issues/158) | shipped |
| P-082 | Import success writes history, notifies, marks requests available and pushes a live event | `internal/import/service.go (handleSuccessfulImport)` | working | kept, without marking Requests available, since Request stages are derived from the Work tree | [Import pipeline](https://github.com/jatassi/SlipStream/issues/158) | planned |
| P-083 | Pending imports list with per-file error and tap to retry | `GET /import/pending`, `POST /import/:id/retry`, `web/src/routes/import/pending-imports-group.tsx` | working | kept; tap to retry is Retry on a waiting or failed file | [Import pipeline](https://github.com/jatassi/SlipStream/issues/158) | shipped |
| P-084 | Manual import page browses server folders and parses and matches each video file | `web/src/routes/import/index.tsx`, `POST /import/scan` | working | kept | [Import pipeline](https://github.com/jatassi/SlipStream/issues/158) | shipped |
| P-085 | One-tap import and Import All for matched files | `web/src/routes/import/use-import-actions.ts`, `POST /import/manual` | working | kept | [Import pipeline](https://github.com/jatassi/SlipStream/issues/158) | shipped |
| P-086 | Edit match dialog with parsed info and a movie or episode picker | `web/src/routes/import/edit-match-dialog.tsx`, `POST /import/manual/preview` | working | kept | [Import pipeline](https://github.com/jatassi/SlipStream/issues/158) | shipped |
| P-087 | Import settings for minimum file size and allowed video extensions | `internal/import/settings.go`, `extension-manager.tsx` | working | kept | [Import pipeline](https://github.com/jatassi/SlipStream/issues/158) | shipped |
| P-088 | Validation level setting that the pipeline never reads | `internal/import/settings.go`, `naming-validation-tab.tsx` | half-built | superseded by one fixed check with the probe before import | [Import pipeline](https://github.com/jatassi/SlipStream/issues/158) | shipped |
| P-089 | Match conflict behavior setting that the pipeline never reads | `internal/import/settings.go`, `naming-matching-tab.tsx` | half-built | superseded by grab-then-parse matching that holds a conflict for review | [Import pipeline](https://github.com/jatassi/SlipStream/issues/158) | shipped |
| P-090 | Unknown media Auto Add setting that the pipeline never reads | `internal/import/settings.go`, `naming-matching-tab.tsx` | half-built | excepted, [maintainer's yes](https://github.com/jatassi/SlipStream/issues/42#issuecomment-6104383476), replaced by Add Work and import in pending imports | [Import pipeline under Editions and Targets](https://github.com/jatassi/SlipStream/issues/42) | - |
| P-091 | Rename toggle per Content Type | `internal/import/module_naming.go`, `/settings/:moduleId/naming` | working | kept; on by default, and with it off an import keeps the downloaded file's name in the Work's folder and only a rename plan moves folders | [Naming and renaming](https://github.com/jatassi/SlipStream/issues/149) | shipped |
| P-092 | Movie folder and file name templates | `internal/modules/movie/path_naming.go`, `naming-movie-tab.tsx` | working | kept | [Naming and renaming](https://github.com/jatassi/SlipStream/issues/149) | shipped |
| P-093 | Series, season and specials folder templates and standard, daily and anime episode templates | `internal/modules/tv/path_naming.go`, `naming-tv-tab.tsx` | working | kept; a series takes the air date template through its Name by air date switch | [Naming and renaming](https://github.com/jatassi/SlipStream/issues/149) | shipped |
| P-094 | Colon replacement modes including smart and custom | `internal/import/module_naming.go`, `naming-tv-tab.tsx` | working | kept | [Naming and renaming](https://github.com/jatassi/SlipStream/issues/149) | shipped |
| P-095 | Multi-episode styles (extend, duplicate, repeat, scene, range, prefixed range) | `internal/modules/tv/path_naming.go` | working | kept | [Naming and renaming](https://github.com/jatassi/SlipStream/issues/149) | shipped |
| P-096 | Naming token catalog with padding, truncation, case and language modifiers | `internal/import/renamer/tokens.go`, `modifiers.go` | working | kept | [Naming and renaming](https://github.com/jatassi/SlipStream/issues/149) | shipped |
| P-097 | Token reference tab and click-to-insert token builder | `naming-token-reference-tab.tsx`, `token-builder-dialog.tsx` | working | kept as a builder sheet per template field, with tokens suggested on `{` | [Naming and renaming](https://github.com/jatassi/SlipStream/issues/149) | shipped |
| P-098 | Live naming preview, pattern validation and filename parse tester | `POST /settings/import/naming/preview`, `filename-tester.tsx` | working | kept; the tester reads each name through `POST /releases/parse` and shows the Work it matches and the path the card's templates give it | [Naming and renaming](https://github.com/jatassi/SlipStream/issues/149) | shipped |
| P-099 | Mass rename of library files with a preview, API only in v1, given a real UI in v2 | `internal/import/rename.go`, `/import/rename/preview`, `/import/rename/execute` | working | kept, with the rename plan as its UI: the Naming card's count, Review all renames, a Work's Rename files… and every Impact | [Naming and renaming](https://github.com/jatassi/SlipStream/issues/149) | shipped |

## Arr migration

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-100 | Auto-detect local Radarr and Sonarr databases | `internal/arrimport/detect.go`, `GET /arrimport/detect-db` | working | kept | [Import from Radarr and Sonarr](https://github.com/jatassi/SlipStream/issues/180) | planned |
| P-101 | Connect to Radarr or Sonarr by database path or URL and API key | `internal/arrimport/reader_sqlite.go`, `reader_api.go`, `POST /arrimport/connect` | working | kept | [Import from Radarr and Sonarr](https://github.com/jatassi/SlipStream/issues/180) | planned |
| P-102 | Map source root folders and quality profiles to SlipStream ones | `GET /arrimport/source/rootfolders`, `GET /arrimport/source/qualityprofiles` | working | kept | [Import from Radarr and Sonarr](https://github.com/jatassi/SlipStream/issues/180) | planned |
| P-103 | Preview and select items to migrate with Ready, Already in Library and Unknown filters | `POST /arrimport/preview`, `web/src/components/arr-import/` | working | kept | [Import from Radarr and Sonarr](https://github.com/jatassi/SlipStream/issues/180) | planned |
| P-104 | Execute library migration linking existing files, with live progress and counts | `internal/arrimport/executor.go`, `POST /arrimport/execute` | working | kept | [Import from Radarr and Sonarr](https://github.com/jatassi/SlipStream/issues/180) | planned |
| P-105 | Config import of clients, indexers, notifications, profiles and naming, API only | `GET /arrimport/config/preview`, `POST /arrimport/config/import` | half-built | kept | [Import from Radarr and Sonarr](https://github.com/jatassi/SlipStream/issues/180) | planned |
| P-106 | Onboarding wizard built around arr migration, in progress | `docs/Remaining-features.md`, `web/src/components/arr-import/` | half-built | kept | [First-run setup](https://github.com/jatassi/SlipStream/issues/150) | shipped |

## Indexers

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-107 | Native indexers with priority, enable, auto search and RSS toggles | `internal/indexer/service.go`, `web/src/routes/settings/download-pipeline/indexers.tsx` | working | kept | [Indexers and Trackers](https://github.com/jatassi/SlipStream/issues/151) | shipped |
| P-108 | Test a saved or unsaved indexer | `POST /indexers/:id/test`, `POST /indexers/test` | working | kept | [Indexers and Trackers](https://github.com/jatassi/SlipStream/issues/151) | shipped |
| P-109 | Cardigann definition catalog with protocol and privacy filters and a dynamic settings form | `internal/indexer/cardigann/manager.go`, `definition-search-table.tsx`, `dynamic-settings-form.tsx` | working | kept | [Indexers and Trackers](https://github.com/jatassi/SlipStream/issues/151) | shipped |
| P-110 | Update definitions from the remote definitions repo plus a custom definitions folder | `internal/indexer/cardigann/repository.go`, `/indexers/definitions` | working | kept, as custom definitions pasted or uploaded in Add Indexer in place of a folder | [Indexers and Trackers](https://github.com/jatassi/SlipStream/issues/151) | shipped |
| P-111 | Tracker login flows with a persisted cookie store | `internal/indexer/cardigann/login.go`, `internal/indexer/cookie_store.go` | working | kept | [Indexers and Trackers](https://github.com/jatassi/SlipStream/issues/151) | shipped |
| P-112 | Generic RSS indexer for RSS-only feeds | `internal/indexer/genericrss/` | working | kept | [Indexers and Trackers](https://github.com/jatassi/SlipStream/issues/151) | shipped |
| P-113 | Content Type applicability derived from Newznab and Torznab categories | `internal/indexer/categories.go` | working | kept | [Indexers and Trackers](https://github.com/jatassi/SlipStream/issues/151) | shipped |
| P-114 | Per-indexer status with failure backoff and health classes | `internal/indexer/status/service.go`, `GET /indexers/status` | working | kept | [Indexers and Trackers](https://github.com/jatassi/SlipStream/issues/151) | shipped |
| P-115 | Per-indexer query and grab rate limits, config file only | `internal/indexer/ratelimit/limiter.go` | working | kept, as per-Indexer settings in the UI | [Indexers and Trackers](https://github.com/jatassi/SlipStream/issues/151) | shipped |
| P-116 | Scheduled indexer health check | `internal/scheduler/tasks/indexerhealth.go` | working | kept | [Indexers and Trackers](https://github.com/jatassi/SlipStream/issues/151) | shipped |
| P-117 | Indexer grab history, API only | `GET /history/indexer`, `GET /search/grab/history` | working | kept as the Indexer page's Recent grabs and `GET /indexers/{id}/grabs` | [Indexers and Trackers](https://github.com/jatassi/SlipStream/issues/151) | shipped |
| P-118 | Indexer mode switch between SlipStream indexers and Prowlarr | `internal/prowlarr/mode.go`, `web/src/components/indexers/indexer-mode-toggle.tsx` | working | superseded by the built-in indexer catalog and the generic Torznab indexer | [Indexers and Trackers](https://github.com/jatassi/SlipStream/issues/151) | shipped |
| P-119 | Prowlarr connection settings with test, save and refresh | `internal/prowlarr/service.go`, `prowlarr-config-form.tsx` | working | superseded by the built-in indexer catalog and the generic Torznab indexer | [Indexers and Trackers](https://github.com/jatassi/SlipStream/issues/151) | shipped |
| P-120 | Prowlarr indexer list with status, capabilities and last failure | `/indexers/prowlarr/indexers`, `prowlarr-indexer-list.tsx` | working | superseded by the built-in indexer catalog and the generic Torznab indexer | [Indexers and Trackers](https://github.com/jatassi/SlipStream/issues/151) | shipped |
| P-121 | Per Prowlarr indexer priority, content type and stats reset | `/indexers/prowlarr/indexers/:id/settings`, `indexer-settings-dialog.tsx` | working | superseded by the built-in indexer catalog and the generic Torznab indexer | [Indexers and Trackers](https://github.com/jatassi/SlipStream/issues/151) | shipped |
| P-122 | Scheduled Prowlarr health check with data refresh | `internal/scheduler/tasks/prowlarrhealth.go` | working | superseded by the built-in indexer catalog and the generic Torznab indexer | [Indexers and Trackers](https://github.com/jatassi/SlipStream/issues/151) | shipped |

## Search and grab

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-123 | Manual release search sheet scoped to a movie, series, season or episode | `web/src/components/search/search-modal.tsx`, `GET /search/movie`, `GET /search/tv` | working | kept as Manual search, opened from every Search button: the hero, a season, an episode, one Edition by Target cell and a Needs you card | [Manual search and grab](https://github.com/jatassi/SlipStream/issues/157) | shipped |
| P-124 | Editable query bar with re-search | `web/src/components/search/search-input-bar.tsx` | working | kept for a scope of one movie or one episode; a wider scope searches each Item's own terms, and a typed query starts a new Manual search | [Manual search and grab](https://github.com/jatassi/SlipStream/issues/157) | shipped |
| P-125 | Sortable results with score, quality, indexer, size, age, peers and a freeleech badge | `web/src/components/search/search-results-table.tsx` | working | kept as All Releases under the plan, sorted by rank, score, quality, Indexer, size, age or seeders, with a Freeleech badge | [Manual search and grab](https://github.com/jatassi/SlipStream/issues/157) | shipped |
| P-126 | Results footer with totals and per-indexer errors | `web/src/components/search/search-footer.tsx` | working | kept as the Searching line, which counts the Indexers that responded while Releases stream in, with each Indexer's outcome, Open Indexer and Retry under its Details | [Manual search and grab](https://github.com/jatassi/SlipStream/issues/157) | shipped |
| P-127 | Grab a release with an optional client choice, plus bulk grab | `internal/indexer/grab/service.go`, `POST /search/grab`, `POST /search/grab/bulk` | working | kept, with client choice per row and Send all to, and the plan as bulk grab, with one Grab button for its ticked rows | [Manual search and grab](https://github.com/jatassi/SlipStream/issues/157) | shipped |
| P-128 | Results deduplicated, filtered, quality enriched and scored | `internal/indexer/search/aggregator.go`, `router.go` | working | kept | [Release parsing and Custom Formats](https://github.com/jatassi/SlipStream/issues/148) | shipped |
| P-129 | Title matching rejects wrong-title releases | `internal/indexer/search/title_match.go` | working | kept | [Release parsing and Custom Formats](https://github.com/jatassi/SlipStream/issues/148) | shipped |
| P-130 | Release parser for resolution, source, codecs, HDR, audio, group, revision, edition, language and packs | `internal/library/scanner/parser.go`, `internal/module/parseutil/` | working | kept | [Release parsing and Custom Formats](https://github.com/jatassi/SlipStream/issues/148) | shipped |
| P-131 | Torrents fetched through the indexer for private trackers with URL fallback | `internal/indexer/grab/service.go (sendViaIndexer)` | working | kept without the URL fallback, excepted by the [maintainer's yes](https://github.com/jatassi/SlipStream/issues/87#issuecomment-6110599137) | [Indexers and Trackers](https://github.com/jatassi/SlipStream/issues/151) | shipped |

## Auto search and RSS

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-132 | Search now for one movie, episode, season or series | `POST /autosearch/movie/:id`, `/autosearch/season/:seriesId/:seasonNumber`, `/autosearch/series/:id` | working | kept | [Automatic search, Backlog search and RSS sync](https://github.com/jatassi/SlipStream/issues/159) | shipped |
| P-133 | Auto search status per item | `GET /autosearch/status/:mediaType/:id` | working | kept | [Automatic search, Backlog search and RSS sync](https://github.com/jatassi/SlipStream/issues/159) | shipped |
| P-134 | Retry a failed movie or episode | `POST /autosearch/retry/movie/:id` | working | kept as Search again, which searches at once | [Automatic search, Backlog search and RSS sync](https://github.com/jatassi/SlipStream/issues/159) | shipped |
| P-135 | Search All missing or upgradable with result toasts | `POST /autosearch/missing/*`, `web/src/routes/missing/use-missing-page.ts` | working | kept | [Automatic search, Backlog search and RSS sync](https://github.com/jatassi/SlipStream/issues/159) | shipped |
| P-136 | Scheduled automatic search with interval and backoff threshold settings | `internal/autosearch/settings.go`, `auto-search-section.tsx` | working | superseded by Backlog search, whose longest gap replaces the threshold | [Automatic search, Backlog search and RSS sync](https://github.com/jatassi/SlipStream/issues/159) | shipped |
| P-137 | Scheduled run refreshes metadata, orders by release date and groups season packs | `internal/autosearch/scheduled.go`, `internal/decisioning/collection.go` | working | kept with the metadata refresh moved into the Metadata refresh task, by the [maintainer's yes](https://github.com/jatassi/SlipStream/issues/116#issuecomment-6113592441) | [Automatic search, Backlog search and RSS sync](https://github.com/jatassi/SlipStream/issues/159) | shipped |
| P-138 | Search on add from the add flow | `internal/library/librarymanager/add.go` | working | kept | [Automatic search, Backlog search and RSS sync](https://github.com/jatassi/SlipStream/issues/159) | shipped |
| P-139 | RSS sync with enable, interval, Run Now and last run status | `internal/rsssync/service.go`, `rss-sync-section.tsx` | working | kept. Its switch is RSS sync's in Settings plus each Indexer's RSS switch | [Automatic search, Backlog search and RSS sync](https://github.com/jatassi/SlipStream/issues/159) | shipped |
| P-140 | RSS sync matches new releases to wanted items and grabs the best | `internal/rsssync/matcher.go`, `cache.go` | working | kept | [Automatic search, Backlog search and RSS sync](https://github.com/jatassi/SlipStream/issues/159) | shipped |
| P-141 | Per-feed RSS health warnings | `internal/rsssync/service.go (reportFeedHealth)` | working | kept | [Automatic search, Backlog search and RSS sync](https://github.com/jatassi/SlipStream/issues/159) | shipped |

## Download clients and queue

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-142 | Download clients with one Address (host, port, TLS and URL base in one URL), credentials, label and On | `internal/downloader/service.go`, `web/src/routes/settings/download-pipeline/clients.tsx` | working | kept without priority, excepted by the [maintainer's yes](https://github.com/jatassi/SlipStream/pull/112) | [External Download Clients](https://github.com/jatassi/SlipStream/issues/155) | shipped |
| P-143 | Client credentials redacted in API responses | `internal/api/handlers_downloads.go` | working | kept | [External Download Clients](https://github.com/jatassi/SlipStream/issues/155) | shipped |
| P-144 | Test a saved or unsaved client | `POST /downloadclients/:id/test`, `POST /downloadclients/test` | working | kept | [External Download Clients](https://github.com/jatassi/SlipStream/issues/155) | shipped |
| P-145 | Scheduled download client health check | `internal/scheduler/tasks/downloadclienthealth.go` | working | kept with health read from the client poll instead of a Scheduled task, by the [maintainer's yes](https://github.com/jatassi/SlipStream/issues/116#issuecomment-6113592441) | [External Download Clients](https://github.com/jatassi/SlipStream/issues/155) | shipped |
| P-146 | Downloads land in a SlipStream subfolder per Content Type | `internal/downloader/service.go (downloadSubDir)` | working | kept | [Built-in torrent client](https://github.com/jatassi/SlipStream/issues/153) | shipped |
| P-147 | Import delay per client | `internal/import/pipeline.go` | working | kept | [External Download Clients](https://github.com/jatassi/SlipStream/issues/155) | shipped |
| P-148 | Cleanup mode and seed ratio target stored but never acted on or shown | `internal/downloader/service.go` | half-built | superseded by the built-in torrent client's seeding goals | [Trackers and seeding goals](https://github.com/jatassi/SlipStream/issues/154) | shipped |
| P-149 | qBittorrent client | `internal/downloader/qbittorrent` | working | kept | [External Download Clients](https://github.com/jatassi/SlipStream/issues/155) | shipped |
| P-150 | Transmission client | `internal/downloader/transmission` | working | kept | [External Download Clients](https://github.com/jatassi/SlipStream/issues/155) | shipped |
| P-151 | Deluge client | `internal/downloader/deluge` | working | kept | [External Download Clients](https://github.com/jatassi/SlipStream/issues/155) | shipped |
| P-152 | rTorrent client | `internal/downloader/rtorrent` | working | kept | [External Download Clients](https://github.com/jatassi/SlipStream/issues/155) | shipped |
| P-153 | Vuze client | `internal/downloader/vuze` | working | excepted, [maintainer's yes](https://github.com/jatassi/SlipStream/issues/3#issuecomment-5988347467) | - | - |
| P-154 | Flood client | `internal/downloader/flood` | working | excepted, [maintainer's yes](https://github.com/jatassi/SlipStream/issues/4#issuecomment-5988473687) | - | - |
| P-155 | Aria2 client | `internal/downloader/aria2` | working | excepted, [maintainer's yes](https://github.com/jatassi/SlipStream/issues/4#issuecomment-5988473687) | - | - |
| P-156 | uTorrent client | `internal/downloader/utorrent` | working | excepted, [maintainer's yes](https://github.com/jatassi/SlipStream/issues/3#issuecomment-5988347467) | - | - |
| P-157 | Hadouken client | `internal/downloader/hadouken` | working | excepted, [maintainer's yes](https://github.com/jatassi/SlipStream/issues/3#issuecomment-5988347467) | - | - |
| P-158 | Synology Download Station client | `internal/downloader/downloadstation` | working | excepted, [maintainer's yes](https://github.com/jatassi/SlipStream/issues/4#issuecomment-5988473687) | - | - |
| P-159 | Freebox Download client | `internal/downloader/freeboxdownload` | working | excepted, [maintainer's yes](https://github.com/jatassi/SlipStream/issues/4#issuecomment-5988473687) | - | - |
| P-160 | rqbit client | `internal/downloader/rqbit` | working | excepted, [maintainer's yes](https://github.com/jatassi/SlipStream/issues/4#issuecomment-5988473687) | - | - |
| P-161 | Tribler client | `internal/downloader/tribler` | working | excepted, [maintainer's yes](https://github.com/jatassi/SlipStream/issues/4#issuecomment-5988473687) | - | - |
| P-162 | SABnzbd client, not creatable and with no usenet grab path | `internal/downloader/sabnzbd`, `internal/indexer/grab/service.go (sendToClient)` | half-built | excepted, [maintainer's yes](https://github.com/jatassi/SlipStream/issues/4#issuecomment-5988473687) | - | - |
| P-163 | NZBGet client, type constant only | `internal/downloader/factory.go` | half-built | excepted, [maintainer's yes](https://github.com/jatassi/SlipStream/issues/4#issuecomment-5988473687) | - | - |
| P-164 | Unified queue across clients with progress, speed, ETA, parsed quality and target slot | `internal/downloader/queue.go`, `web/src/routes/downloads/index.tsx` | working | kept, with Targets in place of slots | [Built-in torrent client](https://github.com/jatassi/SlipStream/issues/153) | shipped |
| P-165 | Queue filter by Content Type | `web/src/routes/downloads/use-activity-page.ts` | working | kept | [Built-in torrent client](https://github.com/jatassi/SlipStream/issues/153) | shipped |
| P-166 | Pause, resume, remove and remove with files | `POST /queue/:id/pause`, `DELETE /queue/:id`, `web/src/routes/downloads/use-queue-row.ts` | working | kept | [Built-in torrent client](https://github.com/jatassi/SlipStream/issues/153) | shipped |
| P-167 | Live queue push with adaptive polling | `internal/downloader/broadcaster.go` | working | kept, pushed over Server-Sent Events | [Built-in torrent client](https://github.com/jatassi/SlipStream/issues/153) | shipped |
| P-168 | Unreachable client banner showing last known data | `web/src/routes/downloads/index.tsx` | working | kept | [External Download Clients](https://github.com/jatassi/SlipStream/issues/155) | shipped |
| P-169 | Completion detection with import attempt backoff | `internal/downloader/completion.go` | working | kept, as [External Download Clients](https://github.com/jatassi/SlipStream/issues/155)' completion rule with the Import's backoff, and no sweep | [Import pipeline](https://github.com/jatassi/SlipStream/issues/158) | shipped |
| P-170 | Downloads removed from the client flip the item to failed | `internal/downloader/completion.go (CheckForDisappearedDownloads)` | working | kept, as [External Download Clients](https://github.com/jatassi/SlipStream/issues/155)' absence rule. A Grab with nothing placed whose torrent its client removed fails `client_removed` | [Import pipeline](https://github.com/jatassi/SlipStream/issues/158) | shipped |

## Notifications

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-171 | Notification connections with per-event toggles, enable and test | `internal/notification/service.go`, `web/src/routes/settings/general/notifications.tsx` | working | kept | [Notifications](https://github.com/jatassi/SlipStream/issues/162) | planned |
| P-172 | Schema-driven provider settings form with advanced fields | `internal/notification/schema.go`, `GET /notifications/schema` | working | kept | [Notifications](https://github.com/jatassi/SlipStream/issues/162) | planned |
| P-173 | Event catalog built from framework and Content Type events | `GET /notifications/events`, `internal/module/framework_events.go` | working | kept | [Notifications](https://github.com/jatassi/SlipStream/issues/162) | planned |
| P-174 | Failing connections back off and recover on success | `internal/notification/service.go (recordFailure)` | working | kept | [Notifications](https://github.com/jatassi/SlipStream/issues/162) | planned |
| P-175 | On Grab event | `internal/api/notification_bridge.go` | working | kept | [Notifications](https://github.com/jatassi/SlipStream/issues/162) | planned |
| P-176 | On Import event | `internal/import/service.go` | working | kept | [Notifications](https://github.com/jatassi/SlipStream/issues/162) | planned |
| P-177 | On Upgrade event | `internal/import/service.go` | working | kept | [Notifications](https://github.com/jatassi/SlipStream/issues/162) | planned |
| P-178 | Movie added and movie deleted events | `internal/library/movies/service.go` | working | kept | [Notifications](https://github.com/jatassi/SlipStream/issues/162) | planned |
| P-179 | Series added and series deleted events | `internal/library/tv/service.go` | working | kept | [Notifications](https://github.com/jatassi/SlipStream/issues/162) | planned |
| P-180 | Health Issue and Health Restored events with opt-in for warnings | `internal/health/service.go` | working | kept | [Notifications](https://github.com/jatassi/SlipStream/issues/162) | planned |
| P-181 | New portal request announced to admin connections | `internal/portal/notifications/service.go (DispatchGenericMessage)` | half-built | kept, v1 never called it; every Admin connection has a New Request switch | [Portal inbox and Member notifications](https://github.com/jatassi/SlipStream/issues/167) | shipped |
| P-182 | On App Update event declared but never dispatched | `internal/notification/types/types.go`, `internal/update` | half-built | kept | [Updates and rollback](https://github.com/jatassi/SlipStream/issues/182) | shipped |
| P-183 | Discord provider with rich embeds and posters | `internal/notification/discord` | working | kept | [Notifications](https://github.com/jatassi/SlipStream/issues/162) | planned |
| P-184 | Telegram provider with topic, silent and links | `internal/notification/telegram` | working | kept | [Notifications](https://github.com/jatassi/SlipStream/issues/162) | planned |
| P-185 | Webhook provider with method, basic auth and custom headers | `internal/notification/webhook` | working | kept | [Notifications](https://github.com/jatassi/SlipStream/issues/162) | planned |
| P-186 | Email provider over SMTP | `internal/notification/email` | working | kept, over the one SMTP setting that also sends Signup, Reset and Member email | [Notifications](https://github.com/jatassi/SlipStream/issues/162) | planned |
| P-187 | Slack provider | `internal/notification/slack` | working | kept | [Notifications](https://github.com/jatassi/SlipStream/issues/162) | planned |
| P-188 | Pushover provider with devices, priority and sound | `internal/notification/pushover` | working | kept | [Notifications](https://github.com/jatassi/SlipStream/issues/162) | planned |
| P-189 | Plex library refresh on import with OAuth sign-in, server and section pick, path mappings and partial refresh | `internal/notification/plex/`, `internal/scheduler/tasks/plexrefresh.go` | working | superseded by the Media Server contract, for Plex, Jellyfin and Emby. Plex signs in with a PIN and a device key, and the Admin picks a server from the account. Each library root has a Path mapping inside one of the server's libraries, so nobody picks a section. Every add, upgrade, rename and removal is sent as a Media Server change, through the server's Reaching Node with the Controller as fallback: a Plex refresh of each folder, or of the section past 10 folders, and a path report on Jellyfin and Emby. A rename keeps watch data, and the server's token is stored sealed | [Media Servers](https://github.com/jatassi/SlipStream/issues/160) | shipped |
| P-190 | Gotify provider, selectable but unsupported | `internal/notification/schema.go`, `internal/notification/factory.go` | half-built | kept | [Notifications](https://github.com/jatassi/SlipStream/issues/162) | planned |
| P-191 | ntfy provider, selectable but unsupported | `internal/notification/schema.go`, `internal/notification/factory.go` | half-built | kept | [Notifications](https://github.com/jatassi/SlipStream/issues/162) | planned |
| P-192 | Pushbullet provider, selectable but unsupported | `internal/notification/schema.go`, `internal/notification/factory.go` | half-built | kept | [Notifications](https://github.com/jatassi/SlipStream/issues/162) | planned |
| P-193 | Join provider, selectable but unsupported | `internal/notification/schema.go`, `internal/notification/factory.go` | half-built | excepted, [maintainer's yes](https://github.com/jatassi/SlipStream/issues/3#issuecomment-5988347467) | [Build the parity matrix from the v1 inventories](https://github.com/jatassi/SlipStream/issues/3) | - |
| P-194 | Apprise provider, selectable but unsupported | `internal/notification/schema.go`, `internal/notification/factory.go` | half-built | kept | [Notifications](https://github.com/jatassi/SlipStream/issues/162) | planned |
| P-195 | Custom Script provider, selectable but unsupported | `internal/notification/schema.go`, `internal/notification/factory.go` | half-built | kept | [Notifications](https://github.com/jatassi/SlipStream/issues/162) | planned |
| P-196 | Prowl provider, type constant only | `internal/notification/types/types.go` | half-built | excepted, [maintainer's yes](https://github.com/jatassi/SlipStream/issues/3#issuecomment-5988347467) | - | - |
| P-197 | Simplepush provider, type constant only | `internal/notification/types/types.go` | half-built | excepted, [maintainer's yes](https://github.com/jatassi/SlipStream/issues/3#issuecomment-5988347467) | - | - |
| P-198 | Signal provider, type constant only | `internal/notification/types/types.go` | half-built | excepted, [maintainer's yes](https://github.com/jatassi/SlipStream/issues/3#issuecomment-5988347467) | - | - |

## Multiple versions

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-199 | Multi-version master toggle gated behind a dry run | `/slots/settings`, `web/src/components/settings/sections/master-toggle-card.tsx` | working | superseded by Targets. A Profile wants any number of Targets with no switch to turn on, and every change that can leave files filling nothing shows its Impact first | [Targets, Profiles and Editions](https://github.com/jatassi/SlipStream/issues/142) | shipped |
| P-200 | Up to three slots with name, enable, quality profile, order and root folder override | `internal/library/slots/service.go`, `/slots`, `web/src/routes/settings/media/version-slots.tsx` | working | superseded by Targets, any number per Profile, each with a name and a place in the Profile's order. A Target has no root folder of its own, since every file of a Work sits in the Work's folder | [Targets, Profiles and Editions](https://github.com/jatassi/SlipStream/issues/142) | shipped |
| P-201 | Slot profiles must be mutually exclusive, with a resolve conflicts modal | `internal/library/quality/exclusivity.go`, `POST /slots/validate`, `resolve-config-modal.tsx` | working | superseded by Targets, which may overlap, since one file can fill several. The Profile editor names a Target another fully contains instead of refusing it | [Targets, Profiles and Editions](https://github.com/jatassi/SlipStream/issues/142) | shipped |
| P-202 | Naming templates must differ per slot, with a resolve naming modal | `internal/library/slots/naming.go`, `POST /slots/validate-naming`, `resolve-naming-modal.tsx` | working | superseded by Targets. A file is named after the first Target it fills, and a Kept file adds ` (extra N)`, so no two files of a Work share a name | [Targets, Profiles and Editions](https://github.com/jatassi/SlipStream/issues/142) | shipped |
| P-203 | Evaluate which slot a release lands in, shown as a slot column in search results | `POST /slots/evaluate`, `release-slot-cell.tsx` | working | superseded by Targets. A search judges each release for every Target it could fill and records each refusal's reasons per Target, and a Grab records the Targets it is meant to fill, both read through the API. The verdict per Target on the manual search sheet arrives with [Manual search and grab](https://github.com/jatassi/SlipStream/issues/157) | [Targets, Profiles and Editions](https://github.com/jatassi/SlipStream/issues/142) | planned |
| P-204 | Disable a slot with a delete, keep or cancel action after an impact check | `GET /slots/:id/disable-check`, `POST /slots/:id/disable-with-action` | working | superseded by Targets. Taking a Target out of a Profile shows its Impact, where the Admin deletes the files it leaves filling nothing, keeps them as Kept files, or cancels | [Targets, Profiles and Editions](https://github.com/jatassi/SlipStream/issues/142) | shipped |
| P-205 | Change a slot profile with a keep, reevaluate or cancel action after a check | `GET /slots/:id/profile-change-check`, `POST /slots/:id/profile-with-action` | working | superseded by Targets. Editing a Target's rules or moving a Work to another Profile shows its Impact, where the Admin deletes the files it leaves filling nothing, keeps them as Kept files, or cancels | [Targets, Profiles and Editions](https://github.com/jatassi/SlipStream/issues/142) | shipped |
| P-206 | Migration dry run preview of existing files per slot, then execute | `internal/library/slots/migration.go`, `web/src/components/slots/DryRunModal/` | working | superseded by Targets. Existing files migrate to the quality their Grab and probe give, and every change previews its Impact before it saves | [Targets, Profiles and Editions](https://github.com/jatassi/SlipStream/issues/142) | shipped |
| P-207 | Review queue for files that could not be auto assigned | `/slots/review-queue` | working | superseded by Targets. A file that fills no Target stays as a Kept file, flagged and named ` (extra N)`, but no page lists Kept files yet. A file an Import can't assign waits in Pending imports, built by [Import pipeline](https://github.com/jatassi/SlipStream/issues/158) | [Targets, Profiles and Editions](https://github.com/jatassi/SlipStream/issues/142) | shipped |
| P-208 | Per-movie and per-episode slot rows with status, monitor, search and file assignment | `/slots/movies/:movieId`, `/slots/episodes/:episodeId`, `web/src/components/series/episode-slot-row.tsx` | working | superseded by Targets. The Work page lists each Item's cells by Edition and Target with their states and the Item's status, and its Search searches every Item with a Want. The rules decide which file fills a cell, so no file is assigned by hand. The Work page draws the cells as the Edition by Target matrix, built on [Targets, Profiles and Editions](https://github.com/jatassi/SlipStream/issues/142) | [Library, the add flow and the Work page](https://github.com/jatassi/SlipStream/issues/145) | planned |
| P-209 | Per-slot status rolls up to the item status | `internal/library/slots/status.go` | working | superseded by Targets. An Item's status rolls up from its cells in the glossary's order | [Targets, Profiles and Editions](https://github.com/jatassi/SlipStream/issues/142) | shipped |
| P-210 | Per-slot search now and multi-slot automatic search grabbing several releases | `/autosearch/movie/:id/slot/:slotId`, `internal/autosearch/slots.go` | working | superseded by Targets. A Work's search grabs the fewest Releases that fill its wanted cells at every Target, and the next search grabs for the Targets still wanted. Automatic search arrived with [Automatic search, Backlog search and RSS sync](https://github.com/jatassi/SlipStream/issues/159) | [Targets, Profiles and Editions](https://github.com/jatassi/SlipStream/issues/142) | shipped |
| P-211 | Grab and manual import into a chosen slot, shown in the queue | `POST /search/grab`, `POST /import/manual`, `internal/downloader/queue.go` | working | superseded by Targets. A Grab records the Edition and the Targets it is meant to fill, and its Details in Activity name them. A manual import, built by [Import pipeline](https://github.com/jatassi/SlipStream/issues/158), picks each file's Work, Items and Edition, and Force fills a chosen Target | [Targets, Profiles and Editions](https://github.com/jatassi/SlipStream/issues/142) | shipped |
| P-212 | Slot assigned, reassigned and unassigned history events | `internal/history/types.go` | working | superseded by Targets. No history records a file starting or stopping filling a Target yet, which needs [Calendar and History](https://github.com/jatassi/SlipStream/issues/163) | [Targets, Profiles and Editions](https://github.com/jatassi/SlipStream/issues/142) | planned |

## Health

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-213 | Health page grouped by category with status, message and since time | `internal/health/service.go`, `web/src/routes/system/health.tsx` | working | kept, with each item's since kept through a restart and the page updated live | [Health](https://github.com/jatassi/SlipStream/issues/143) | shipped |
| P-214 | Test one health item or a whole category | `POST /system/health/:category/test`, `POST /system/health/:category/:id/test` | working | kept as Check now on a category or an item, with Check all, its result becoming the item's state | [Health](https://github.com/jatassi/SlipStream/issues/143) | shipped |
| P-215 | Scheduled storage check with free space warning and error thresholds | `internal/scheduler/tasks/storagehealth.go` | working | kept as a 5-minute sample per Node with absolute or percentage thresholds, globally and per volume, defaulting to 100 GB and 20 GB free instead of v1's 20% and 5%, by the [maintainer's yes](https://github.com/jatassi/SlipStream/issues/116#issuecomment-6113592441) | [Health](https://github.com/jatassi/SlipStream/issues/143) | shipped |
| P-216 | Health check intervals and thresholds, config file only | `internal/config/config.go` | working | kept with every interval and threshold settable in the UI, by the [maintainer's yes](https://github.com/jatassi/SlipStream/issues/116#issuecomment-6113592441) | [Health](https://github.com/jatassi/SlipStream/issues/143) | shipped |
| P-217 | Health warnings on settings hub rows and the dashboard | `web/src/routes/settings/use-health-warnings.ts`, `web/src/components/dashboard/health-group.tsx` | working | kept. The settings-row half shipped with Health, and the dashboard half with [Home](https://github.com/jatassi/SlipStream/issues/164) | [Health](https://github.com/jatassi/SlipStream/issues/143) | shipped |
| P-218 | Port and firewall status check across Windows, macOS and Linux firewalls | `internal/firewall/`, `GET /system/firewall`, `firewall-status-panel.tsx` | working | kept | [Reachability diagnostic](https://github.com/jatassi/SlipStream/issues/176) | shipped |

## Calendar, history and activity

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-219 | Calendar month view with Today and per-day events | `web/src/components/calendar/calendar-month-view.tsx`, `GET /calendar` | working | kept | [Calendar and History](https://github.com/jatassi/SlipStream/issues/163) | planned |
| P-220 | Calendar list view of the next 30 days | `web/src/components/calendar/calendar-list-view.tsx` | working | kept | [Calendar and History](https://github.com/jatassi/SlipStream/issues/163) | planned |
| P-221 | Calendar events for digital and physical releases and air dates, collapsed per season | `internal/calendar/service.go`, `event-presentation.ts` | working | kept | [Calendar and History](https://github.com/jatassi/SlipStream/issues/163) | planned |
| P-222 | Theatrical release events emitted but not shown | `internal/calendar/service.go`, `web/src/types/calendar.ts` | half-built | kept | [Calendar and History](https://github.com/jatassi/SlipStream/issues/163) | planned |
| P-223 | History list grouped by day with load more | `internal/history/service.go`, `web/src/routes/history/history.tsx` | working | kept | [Calendar and History](https://github.com/jatassi/SlipStream/issues/163) | planned |
| P-224 | History filters by Content Type, event type and date preset | `web/src/routes/history/history-filters.tsx`, `GET /history` | working | kept | [Calendar and History](https://github.com/jatassi/SlipStream/issues/163) | planned |
| P-225 | Grabbed, deleted and failed history events not offered as filters | `web/src/types/history.ts` | half-built | kept | [Calendar and History](https://github.com/jatassi/SlipStream/issues/163) | planned |
| P-226 | Clear all history | `DELETE /history` | working | kept | [Calendar and History](https://github.com/jatassi/SlipStream/issues/163) | planned |
| P-227 | History retention setting with nightly cleanup | `internal/history/settings.go`, `use-history-retention.ts` | working | kept with cleanup run by Housekeeping, by the [maintainer's yes](https://github.com/jatassi/SlipStream/issues/116#issuecomment-6113592441) | [Calendar and History](https://github.com/jatassi/SlipStream/issues/163) | planned |

## Scheduled tasks

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-228 | Scheduled tasks page with last run, next run, running state and Run Now | `internal/scheduler/scheduler.go`, `web/src/routes/system/tasks.tsx` | working | kept with last result, run history and Nodes, by the [maintainer's yes](https://github.com/jatassi/SlipStream/issues/116#issuecomment-6113592441) | [Scheduled tasks](https://github.com/jatassi/SlipStream/issues/138) | shipped |
| P-229 | Task schedules fixed apart from auto search and RSS intervals | `internal/scheduler/tasks/` | working | superseded by every cadence being settable, by the [maintainer's yes](https://github.com/jatassi/SlipStream/issues/116#issuecomment-6113592441) | [Scheduled tasks](https://github.com/jatassi/SlipStream/issues/138) | shipped |
| P-230 | Daily library scan of all root folders | `internal/scheduler/tasks/ (library-scan)` | working | kept | [Library scan and file probe](https://github.com/jatassi/SlipStream/issues/147) | shipped |
| P-231 | Daily refresh of unreleased metadata | `internal/scheduler/tasks/ (unreleased-refresh)` | working | kept and widened to every Work on a tiered schedule, by the [maintainer's yes](https://github.com/jatassi/SlipStream/issues/116#issuecomment-6113592441) | [Movies](https://github.com/jatassi/SlipStream/issues/144) | shipped |

## Auth and API

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-232 | Single fixed Administrator account created at first run with a 4-digit PIN from localhost | `POST /auth/setup`, `web/src/routes/auth/setup.tsx` | working | superseded by one identity with an admin permission | [Accounts, sign-in and Signup links](https://github.com/jatassi/SlipStream/issues/137) | planned |
| P-233 | Shared login page for admin and portal users with remembered username | `web/src/routes/requests/auth/login.tsx`, `internal/auth/handlers.go` | working | kept, with a remembered email | [Accounts, sign-in and Signup links](https://github.com/jatassi/SlipStream/issues/137) | planned |
| P-234 | Sessions as JWTs, 24 hours for admins and 30 days for portal users | `internal/auth/service.go` | working | kept, as opaque cookie sessions with one 30-day sliding lifetime | [Accounts, sign-in and Signup links](https://github.com/jatassi/SlipStream/issues/137) | planned |
| P-235 | Change PIN and PIN re-confirmation for sensitive actions | `/requests/auth/profile`, `/requests/auth/verify-pin`, `change-pin-dialog.tsx` | working | kept | [Accounts, sign-in and Signup links](https://github.com/jatassi/SlipStream/issues/137) | planned |
| P-236 | Admin passkeys with register, sign in, rename and delete | `internal/auth/passkey.go`, `web/src/components/portal/passkey-manager.tsx` | working | kept | [Accounts, sign-in and Signup links](https://github.com/jatassi/SlipStream/issues/137) | planned |
| P-237 | Passkey relying party settings for RP ID, allowed origins and display name | `internal/api/webauthn_settings.go`, `webauthn-rp-config.tsx` | working | superseded by one relying party per address | [Accounts, sign-in and Signup links](https://github.com/jatassi/SlipStream/issues/137) | planned |
| P-238 | Auth rate limit with progressive lockout | `internal/api/ratelimit/auth_limiter.go` | working | kept, as stored per-Account PIN failures | [Accounts, sign-in and Signup links](https://github.com/jatassi/SlipStream/issues/137) | planned |
| P-239 | Security headers, body size limit and same-origin CORS | `internal/api/middleware/security.go` | working | kept | [API, sign-in and live updates](https://github.com/jatassi/SlipStream/issues/129) | planned |
| P-240 | API key generated and regenerable but accepted nowhere | `POST /settings/apikey`, `internal/api/handlers_system.go` | half-built | kept | [Accounts, sign-in and Signup links](https://github.com/jatassi/SlipStream/issues/137) | planned |

## Live updates

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-241 | Admin WebSocket with reconnect that drives queue, progress, tasks, health and library refresh | `internal/websocket/hub.go`, `web/src/stores/websocket.ts` | working | superseded by a Server-Sent Events stream with reconnect | [API, sign-in and live updates](https://github.com/jatassi/SlipStream/issues/129) | planned |
| P-242 | Library entity added, updated and deleted events | `internal/websocket/hub.go` | working | kept | [Library, the add flow and the Work page](https://github.com/jatassi/SlipStream/issues/145) | planned |
| P-243 | Live events for search, grab, auto search, RSS, import, rename, history, health, indexers, artwork, tasks, updates, logs and requests | `internal/websocket/hub.go`, `web/src/stores/ws-message-handlers.ts` | working | kept. The Walking skeleton delivers the mechanism and the search, grab, import and indexer events (`grabs.search-changed`, `grabs.changed`, `files.changed`, `indexers.changed`); each other subject's spec adds its own | [Walking skeleton](https://github.com/jatassi/SlipStream/issues/134) | planned |

## System and logs

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-244 | Server port setting with restart notice | `internal/api/handlers_system.go`, `server-section.tsx` | working | kept | [System settings and logs](https://github.com/jatassi/SlipStream/issues/139) | shipped |
| P-245 | External access toggle between localhost and LAN with a warning | `server-section.tsx`, `GET/PUT /settings` | working | kept | [Reachability diagnostic](https://github.com/jatassi/SlipStream/issues/176) | shipped |
| P-246 | Port fallback across 10 ports with the actual port shown | `internal/config (FindAvailablePort)`, `server-section.tsx` | working | kept | [System settings and logs](https://github.com/jatassi/SlipStream/issues/139) | shipped |
| P-247 | Log level setting and copy log path | `internal/logger/`, `server-section.tsx` | working | kept | [System settings and logs](https://github.com/jatassi/SlipStream/issues/139) | shipped |
| P-248 | Log rotation settings for size, backups, age and compression | `internal/logger/`, `server-section.tsx` | working | kept | [System settings and logs](https://github.com/jatassi/SlipStream/issues/139) | shipped |
| P-249 | Live log viewer with level filter, search, pause and clear | `internal/api/logs.go`, `web/src/routes/system/logs.tsx` | working | kept | [System settings and logs](https://github.com/jatassi/SlipStream/issues/139) | shipped |
| P-250 | Download the current log file | `GET /system/logs/download` | working | kept | [System settings and logs](https://github.com/jatassi/SlipStream/issues/139) | shipped |
| P-251 | Status endpoint with version, counts and feature flags | `GET /status` | working | kept | [API, sign-in and live updates](https://github.com/jatassi/SlipStream/issues/129) | planned |
| P-252 | Enable or disable a Content Type, API only | `GET/PUT /settings/modules` | working | kept | [Content Type contract and the music test type](https://github.com/jatassi/SlipStream/issues/133) | planned |
| P-253 | Network services retry with backoff when offline at boot | `internal/startup/retry.go` | working | kept | [Movies](https://github.com/jatassi/SlipStream/issues/144) | shipped |
| P-254 | Config from environment, .env and config.yaml with defaults | `internal/config/config.go`, `configs/config.example.yaml` | working | kept | [Node runtime and configuration](https://github.com/jatassi/SlipStream/issues/127) | planned |

## Developer mode

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-255 | Runtime developer mode toggle on dev builds that swaps to a separate dev database | `internal/api/devmode.go`, `header-dev-mode.tsx` | working | superseded by the Fake world | [Offline mode and verify-slipstream](https://github.com/jatassi/SlipStream/issues/135) | shipped |
| P-256 | Mock metadata, indexer, download client and notifier in developer mode | `internal/metadata/mock`, `internal/indexer/mock`, `internal/downloader/mock`, `internal/notification/mock` | working | superseded by the Fake world | [Offline mode and verify-slipstream](https://github.com/jatassi/SlipStream/issues/135) | shipped |
| P-257 | Fast forward a mock download and add a mock download for testing | `POST /queue/:id/fastforward`, `download-client-dialog.tsx` | working | superseded by the Fake world | [Offline mode and verify-slipstream](https://github.com/jatassi/SlipStream/issues/135) | shipped |
| P-258 | Virtual filesystem with sample multi-version and partial TV content | `internal/filesystem/mock/virtualfs.go` | working | superseded by the Fake world | [Offline mode and verify-slipstream](https://github.com/jatassi/SlipStream/issues/135) | shipped |
| P-259 | Sample library, test slots and profiles seeded in developer mode | `internal/api/devmode.go (populateMockMedia, setupDevModeSlots)` | working | superseded by the Fake world | [Offline mode and verify-slipstream](https://github.com/jatassi/SlipStream/issues/135) | shipped |
| P-260 | Prowlarr mode overridden in developer mode | `internal/prowlarr/mode.go` | working | out of scope | [Offline mode boundary](https://github.com/jatassi/SlipStream/issues/26) | - |
| P-261 | Force Loading switch that shows every loading skeleton | `web/src/components/layout/dev-mode-controls.tsx` | working | superseded by generated MSW mocks | [Web app foundations](https://github.com/jatassi/SlipStream/issues/131) | planned |
| P-262 | Release parse and profile match debug tools | `internal/library/slots/debug.go`, `slot-debug-panel.tsx` | working | kept as the tester in Settings > Targets and Profiles > Custom Formats, for Admins | [Release parsing and Custom Formats](https://github.com/jatassi/SlipStream/issues/148) | shipped |
| P-263 | Update state debug switcher | `web/src/routes/system/use-update-page.ts (DEBUG_STATE_CONFIG)` | working | superseded by the Fake world | [Updates and rollback](https://github.com/jatassi/SlipStream/issues/182) | shipped |
| P-264 | Controls showcase page | `web/src/routes/dev/` | working | excepted, [maintainer's yes](https://github.com/jatassi/SlipStream/issues/3#issuecomment-5988347467) | - | - |
| P-265 | Mock fixture tooling that pulls real TMDB, TVDB and indexer data | `cmd/fetchmockdata`, `cmd/convertmockdata` | working | excepted, [maintainer's yes](https://github.com/jatassi/SlipStream/issues/26#issuecomment-6110255462) | [Offline mode boundary](https://github.com/jatassi/SlipStream/issues/26) | - |

## Updates

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-266 | Update page with check, install, cancel, progress, release notes and failure retry | `internal/update/service.go`, `web/src/routes/system/update.tsx` | working | kept | [Updates and rollback](https://github.com/jatassi/SlipStream/issues/182) | shipped |
| P-267 | Update check daily and on start against GitHub Releases with per-platform assets | `internal/scheduler/tasks/update.go`, `internal/update/service.go` | working | kept | [Updates and rollback](https://github.com/jatassi/SlipStream/issues/182) | shipped |
| P-268 | Self-replace install that relaunches the app | `internal/update/`, `cmd/slipstream/main.go (--complete-update)` | working | kept | [Updates and rollback](https://github.com/jatassi/SlipStream/issues/182) | shipped |
| P-269 | Auto-install setting with no UI | `GET/PUT /update/settings` | half-built | kept | [Updates and rollback](https://github.com/jatassi/SlipStream/issues/182) | shipped |
| P-270 | Pre-update database backup that only logs | `internal/update/service.go (backupDatabase)` | half-built | kept, as a Backup before every migration | [Backups and restore](https://github.com/jatassi/SlipStream/issues/174) | shipped |
| P-271 | Linux stub launcher so packaged installs update without sudo | `cmd/stub/main.go` | working | kept | [Updates and rollback](https://github.com/jatassi/SlipStream/issues/182) | shipped |

## Packaging

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-272 | Windows tray icon with Open and Quit | `internal/platform/app_windows.go` | working | kept | [Packages and run modes](https://github.com/jatassi/SlipStream/issues/181) | planned |
| P-273 | Windows MSI installer with Start Menu, Desktop and Startup shortcuts | `scripts/windows/installer.wxs` | working | kept | [Packages and run modes](https://github.com/jatassi/SlipStream/issues/181) | planned |
| P-274 | Windows portable ZIP | `.github/workflows/release.yml` | working | kept | [Packages and run modes](https://github.com/jatassi/SlipStream/issues/181) | planned |
| P-275 | macOS menu bar item with start at login | `internal/platform/app_darwin.go`, `scripts/macos/com.slipstream.slipstream.plist` | working | kept | [Packages and run modes](https://github.com/jatassi/SlipStream/issues/181) | planned |
| P-276 | macOS DMG for arm64 and amd64 | `scripts/macos/create-dmg.sh` | working | kept for arm64 only, amd64 excepted by the [maintainer's yes](https://github.com/jatassi/SlipStream/issues/126#issuecomment-6117170834) | [Packages and run modes](https://github.com/jatassi/SlipStream/issues/181) | planned |
| P-277 | Linux deb and rpm packages | `scripts/linux/postinstall.sh`, `.github/workflows/release.yml` | working | kept | [Packages and run modes](https://github.com/jatassi/SlipStream/issues/181) | planned |
| P-278 | Linux AppImage | `scripts/linux/create-appimage.sh` | working | kept | [Packages and run modes](https://github.com/jatassi/SlipStream/issues/181) | planned |
| P-279 | Linux portable tarballs for amd64 and arm64 | `.github/workflows/release.yml` | working | kept | [Packages and run modes](https://github.com/jatassi/SlipStream/issues/181) | planned |
| P-280 | Linux systemd user unit shipped as a doc, startup helpers never called | `scripts/linux/slipstream.service`, `internal/platform/app_linux.go` | half-built | kept | [Packages and run modes](https://github.com/jatassi/SlipStream/issues/181) | planned |
| P-281 | Console mode flag on any OS | `cmd/slipstream/main.go (--no-tray)` | working | kept | [Packages and run modes](https://github.com/jatassi/SlipStream/issues/181) | planned |
| P-282 | First run opens the browser | `internal/platform/util.go`, `cmd/slipstream/main.go` | working | kept | [Packages and run modes](https://github.com/jatassi/SlipStream/issues/181) | planned |
| P-283 | OS-standard data and log paths | `internal/config/config.go` | working | kept | [Packages and run modes](https://github.com/jatassi/SlipStream/issues/181) | planned |
| P-284 | Release CI uploads every package to GitHub Releases | `.github/workflows/release.yml` | working | kept | [Packages and run modes](https://github.com/jatassi/SlipStream/issues/181) | planned |

## Module system

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-285 | Media kinds as self-contained modules behind one registry | `internal/module/interfaces.go`, `internal/module/registry` | half-built | superseded by the Content Type contract | [Content Type contract and the music test type](https://github.com/jatassi/SlipStream/issues/133) | planned |
| P-286 | Movies as a Content Type | `internal/modules/movie` | working | kept | [Movies](https://github.com/jatassi/SlipStream/issues/144) | shipped |
| P-287 | TV as a Content Type with series, seasons and episodes | `internal/modules/tv` | working | kept | [TV](https://github.com/jatassi/SlipStream/issues/146) | shipped |
| P-288 | Content Type declared events, naming contexts, calendar items, presets and portal provisioning | `internal/modules/movie/module.go`, `internal/modules/tv/module.go` | working | superseded by the Content Type contract | [Content Type contract and the music test type](https://github.com/jatassi/SlipStream/issues/133) | planned |
| P-289 | New module scaffolder | `scripts/new-module`, `make new-module` | working | superseded by the Content Type contract | [Content Type contract and the music test type](https://github.com/jatassi/SlipStream/issues/133) | planned |
| P-290 | Module validation command | `slipstream validate-module` | working | superseded by the Content Type contract | [Content Type contract and the music test type](https://github.com/jatassi/SlipStream/issues/133) | planned |
| P-291 | Music Content Type promised by the module docs | `internal/module/interfaces.go`, `docs/module-system-spec.md` | not started | out of scope | [The Content Type contract](https://github.com/jatassi/SlipStream/issues/5) | - |

## Requests portal admin

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-292 | Enable or disable the requests portal, with a disabled banner on the queue | `internal/portal/admin/settings_handlers.go`, `web/src/routes/requests-admin/settings.tsx` | working | kept | [Requests and approval](https://github.com/jatassi/SlipStream/issues/165) | shipped |
| P-293 | Default weekly request quotas per Content Type | `internal/portal/quota/service.go`, `web/src/routes/requests-admin/settings.tsx` | working | kept | [Requests and approval](https://github.com/jatassi/SlipStream/issues/165) | shipped |
| P-294 | Default root folder for requested content | `web/src/routes/requests-admin/settings.tsx` | working | superseded by the Content Type's default root | [Requests and approval](https://github.com/jatassi/SlipStream/issues/165) | shipped |
| P-295 | Notify on new requests with an admin channel list | `internal/portal/notifications/service.go`, `web/src/routes/requests-admin/settings.tsx` | half-built | kept, v1 stored the switch and never read it; Requests settings link to the New Request switches | [Portal inbox and Member notifications](https://github.com/jatassi/SlipStream/issues/167) | shipped |
| P-296 | Portal search rate limit per user | `internal/portal/ratelimit/search_limiter.go` | working | kept | [Requests and approval](https://github.com/jatassi/SlipStream/issues/165) | shipped |
| P-297 | Request queue with Pending, Approved, Downloading, Available and Denied segments | `web/src/routes/requests-admin/index.tsx` | working | kept with Approved and Downloading merged into In progress, by the [maintainer's yes](https://github.com/jatassi/SlipStream/issues/88#issuecomment-6110902226) | [Requests and approval](https://github.com/jatassi/SlipStream/issues/165) | shipped |
| P-298 | Request row with poster, type, seasons, requester and age | `web/src/routes/requests-admin/request-row.tsx` | working | kept | [Requests and approval](https://github.com/jatassi/SlipStream/issues/165) | shipped |
| P-299 | Approve, deny with a reason shown to the requester, or delete a request | `internal/portal/admin/requests_handlers.go`, `deny-sheet.tsx` | working | kept | [Requests and approval](https://github.com/jatassi/SlipStream/issues/165) | shipped |
| P-300 | Approve and Manual Search stepping through each requested season | `web/src/routes/requests-admin/request-search-modal.tsx` | working | kept, as Approve and search by hand opening the Work page | [Requests and approval](https://github.com/jatassi/SlipStream/issues/165) | shipped |
| P-301 | Approve and Auto Search with result toasts | `web/src/routes/requests-admin/use-request-approve.ts` | working | kept, as approval searching at once | [Requests and approval](https://github.com/jatassi/SlipStream/issues/165) | shipped |
| P-302 | Batch approve, deny and delete, API only | `POST /admin/requests/batch/approve` | half-built | kept | [Requests and approval](https://github.com/jatassi/SlipStream/issues/165) | shipped |
| P-303 | Portal users list with quota usage, enable, disable, edit and delete | `internal/portal/admin/users_handlers.go`, `web/src/routes/requests-admin/users.tsx` | working | kept | [Requests and approval](https://github.com/jatassi/SlipStream/issues/165) | shipped |
| P-304 | Edit a portal user's quality profile per Content Type and auto-approve | `web/src/routes/requests-admin/user-edit-sheet.tsx` | working | kept for auto-approve; the per-Member profile is excepted by the [maintainer's yes](https://github.com/jatassi/SlipStream/issues/88#issuecomment-6110902226) | [Requests and approval](https://github.com/jatassi/SlipStream/issues/165) | shipped |
| P-305 | Per-user quota override, API only | `/admin/requests/users/:id/quota` | half-built | kept | [Requests and approval](https://github.com/jatassi/SlipStream/issues/165) | shipped |
| P-306 | Invite a user with profile and auto-approve, creating a link | `internal/portal/invitations/service.go`, `web/src/routes/requests-admin/invite-sheet.tsx` | working | kept without a profile, excepted by the [maintainer's yes](https://github.com/jatassi/SlipStream/issues/88#issuecomment-6110902226) | [Requests and approval](https://github.com/jatassi/SlipStream/issues/165) | shipped |
| P-307 | Invitations list with expiry, copy link, resend and delete | `internal/portal/admin/invitations_handlers.go`, `web/src/routes/requests-admin/users.tsx` | working | kept | [Accounts, sign-in and Signup links](https://github.com/jatassi/SlipStream/issues/137) | planned |
| P-308 | Auto-approve when the user flag or the profile allows it | `internal/portal/autoapprove/service.go` | working | kept for the Member flag; the profile flag is excepted by the [maintainer's yes](https://github.com/jatassi/SlipStream/issues/88#issuecomment-6110902226) | [Requests and approval](https://github.com/jatassi/SlipStream/issues/165) | shipped |
| P-309 | Request status tracked from library events, including per-season completion | `internal/portal/requests/status_tracker.go` | working | superseded by Request stages derived from the Work tree | [Requests and approval](https://github.com/jatassi/SlipStream/issues/165) | shipped |

## Requests portal user side

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-310 | Invite signup page that validates the token and sets a PIN | `web/src/routes/requests/auth/signup.tsx`, `internal/auth/handlers.go` | working | kept | [Accounts, sign-in and Signup links](https://github.com/jatassi/SlipStream/issues/137) | planned |
| P-311 | Self-service invitation resend endpoint with no UI | `POST /requests/auth/resend` | half-built | excepted, [maintainer's yes](https://github.com/jatassi/SlipStream/pull/112) | [Portal onboarding flow and emails](https://github.com/jatassi/SlipStream/issues/24) | - |
| P-312 | Portal disabled screen on login, signup and inside the app | `web/src/components/portal/portal-auth-guard.tsx` | working | kept as the Requests-off state inside a working portal, with no portal switch | [Member portal](https://github.com/jatassi/SlipStream/issues/166) | shipped |
| P-313 | Sign in with passkey with PIN fallback | `web/src/components/portal/`, `internal/auth/passkey_handlers.go` | working | kept | [Accounts, sign-in and Signup links](https://github.com/jatassi/SlipStream/issues/137) | planned |
| P-314 | Prompt to set up a passkey after login with don't show again | `web/src/components/portal/passkey-prompt-modal.tsx` | working | kept | [Accounts, sign-in and Signup links](https://github.com/jatassi/SlipStream/issues/137) | planned |
| P-315 | Deep link that opens passkey registration | `web/src/components/portal/passkey-deep-link.ts` | working | kept | [Accounts, sign-in and Signup links](https://github.com/jatassi/SlipStream/issues/137) | planned |
| P-316 | Portal settings with Security tab, Notifications tab and logout | `web/src/routes/requests/settings.tsx` | working | kept | [Portal inbox and Member notifications](https://github.com/jatassi/SlipStream/issues/167) | shipped |
| P-317 | Admin sessions can use the portal pages | `internal/portal/requests/handlers.go` | working | kept | [Accounts, sign-in and Signup links](https://github.com/jatassi/SlipStream/issues/137) | planned |
| P-318 | Portal header with search, library link, bell and settings | `web/src/components/portal/portal-header.tsx` | working | kept | [Member portal](https://github.com/jatassi/SlipStream/issues/166) | shipped |
| P-319 | In-app inbox with unread badge and mark read | `internal/portal/notifications/inbox_handlers.go`, `web/src/components/portal/notification-bell.tsx` | working | kept | [Portal inbox and Member notifications](https://github.com/jatassi/SlipStream/issues/167) | shipped |
| P-320 | Active downloads strip for the user's requests, matched client side by title | `web/src/components/portal/portal-downloads.tsx` | half-built | kept, matched server-side by the Grab's Work and Items | [Member portal](https://github.com/jatassi/SlipStream/issues/166) | shipped |
| P-321 | Portal live updates by polling | `web/src/hooks/portal/use-requests.ts` | working | kept, pushed over Server-Sent Events | [Member portal](https://github.com/jatassi/SlipStream/issues/166) | shipped |
| P-322 | My requests list with Mine and All tabs | `web/src/routes/requests/index.tsx` | working | kept | [Member portal](https://github.com/jatassi/SlipStream/issues/166) | shipped |
| P-323 | Request card with status badge and inline download progress | `web/src/lib/request-status-config.tsx`, `request-download-progress.tsx` | working | kept with Delayed in place of Failed, by the [maintainer's yes](https://github.com/jatassi/SlipStream/issues/88#issuecomment-6110902226) | [Member portal](https://github.com/jatassi/SlipStream/issues/166) | shipped |
| P-324 | Request list status tabs and sorting from the spec, not shipped | `docs/external-requests-spec.md`, `web/src/routes/requests/index.tsx` | half-built | kept | [Member portal](https://github.com/jatassi/SlipStream/issues/166) | shipped |
| P-325 | TMDB search split into In Library and Request sections | `internal/portal/search/handlers.go`, `web/src/routes/requests/search.tsx` | working | kept | [Member portal](https://github.com/jatassi/SlipStream/issues/166) | shipped |
| P-326 | Search card states for requested, watching, available, partial seasons and progress | `web/src/components/search/external-media-card.tsx`, `season-availability-badge.tsx` | working | kept | [Member portal](https://github.com/jatassi/SlipStream/issues/166) | shipped |
| P-327 | Movie in the library without files stays requestable | `internal/portal/requests/library_check.go` | working | kept | [Member portal](https://github.com/jatassi/SlipStream/issues/166) | shipped |
| P-328 | Request allowed when the user's profile points at an empty slot | `internal/portal/requests/library_check.go` | working | superseded by the Content Type's default Profile | [Member portal](https://github.com/jatassi/SlipStream/issues/166) | shipped |
| P-329 | More info modal with credits, ratings, awards, cast and seasons | `web/src/components/search/media-info-modal.tsx` | working | kept | [Member portal](https://github.com/jatassi/SlipStream/issues/166) | shipped |
| P-330 | One-tap movie request, with Watch offered for a duplicate | `web/src/routes/requests/use-request-search.ts` | working | kept | [Member portal](https://github.com/jatassi/SlipStream/issues/166) | shipped |
| P-331 | Series request dialog with per-season picks, specials and monitor future episodes | `web/src/routes/requests/series-request-dialog.tsx` | working | kept | [Member portal](https://github.com/jatassi/SlipStream/issues/166) | shipped |
| P-332 | Episode requests in the data model with no UI | `web/src/types/portal.ts` | half-built | kept | [Member portal](https://github.com/jatassi/SlipStream/issues/166) | shipped |
| P-333 | Requests use the user's assigned profile and the admin default root folder | `internal/portal/requests/service.go` | working | superseded by the Content Type's default Profile and root | [Member portal](https://github.com/jatassi/SlipStream/issues/166) | shipped |
| P-334 | Auto-approved requests consume quota, add to the library and search, or stay pending over quota | `internal/portal/autoapprove/service.go`, `internal/portal/requests/searcher.go` | working | kept | [Member portal](https://github.com/jatassi/SlipStream/issues/166) | shipped |
| P-335 | Weekly quotas per Content Type with lazy reset | `internal/portal/quota/service.go` | working | kept, as weekly limits counted from Requests in the current week | [Member portal](https://github.com/jatassi/SlipStream/issues/166) | shipped |
| P-336 | Request detail with dates, requester, denial reason, status and progress | `web/src/routes/requests/$id.tsx` | working | kept with the denial reason shown only to the requester and Watchers, by the [maintainer's yes](https://github.com/jatassi/SlipStream/issues/88#issuecomment-6110902226) | [Member portal](https://github.com/jatassi/SlipStream/issues/166) | shipped |
| P-337 | Watch or unwatch a request, and cancel your own pending request | `internal/portal/requests/watchers.go`, `request-detail-header.tsx` | working | kept | [Member portal](https://github.com/jatassi/SlipStream/issues/166) | shipped |
| P-338 | Portal library of available movies and series with requests for missing seasons | `internal/portal/library/handlers.go`, `web/src/routes/requests/library.tsx` | working | kept | [Member portal](https://github.com/jatassi/SlipStream/issues/166) | shipped |
| P-339 | User-owned notification channels with approved, denied and available toggles | `internal/portal/notifications/service.go`, `notification-channels-card.tsx` | working | kept | [Portal inbox and Member notifications](https://github.com/jatassi/SlipStream/issues/167) | shipped |
| P-340 | Requester and watchers notified through channels and the inbox | `internal/portal/notifications/service.go` | working | kept | [Portal inbox and Member notifications](https://github.com/jatassi/SlipStream/issues/167) | shipped |

## API surface

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-341 | REST API under /api/v1 with bearer JWT | `internal/api/routes.go` | working | kept, with a cookie session or the `X-Api-Key` header | [API, sign-in and live updates](https://github.com/jatassi/SlipStream/issues/129) | planned |
| P-342 | Public liveness and status endpoints | `GET /health`, `GET /api/v1/status` | working | kept | [API, sign-in and live updates](https://github.com/jatassi/SlipStream/issues/129) | planned |
| P-343 | Portal REST contract for auth, requests, search, library, notifications and inbox | `internal/portal/requests/handlers.go`, `internal/auth/handlers.go` | working | kept; its notifications half shipped in S42 (Portal inbox and Member notifications) | [Member portal](https://github.com/jatassi/SlipStream/issues/166) | planned |
| P-344 | Admin request management REST for requests, users, invitations and settings | `internal/portal/admin/` | working | kept | [Requests and approval](https://github.com/jatassi/SlipStream/issues/165) | shipped |
| P-345 | Admin WebSocket at /ws with the token in the subprotocol | `internal/websocket/hub.go` | working | superseded by a Server-Sent Events stream on the session cookie | [API, sign-in and live updates](https://github.com/jatassi/SlipStream/issues/129) | planned |

## Not-started items

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-346 | Config backup and restore | `docs/Remaining-features.md` | not started | kept, as Backups of the whole Controller database | [Backups and restore](https://github.com/jatassi/SlipStream/issues/174) | shipped |
| P-347 | Dashboard rework | `docs/Remaining-features.md` | not started | superseded by the UI redesign | [Home](https://github.com/jatassi/SlipStream/issues/164) | shipped |
| P-348 | Transcode during import tied to slots | `docs/Remaining-features.md` | not started | superseded by Conversion | [Conversion](https://github.com/jatassi/SlipStream/issues/169) | planned |
| P-349 | TRaSH Guides import | `docs/Remaining-features.md` | not started | kept | [TRaSH Guides import](https://github.com/jatassi/SlipStream/issues/178) | shipped |
| P-350 | Credential encryption at rest | `docs/Production-Readiness-Checklist.md` | not started | kept | [Accounts, sign-in and Signup links](https://github.com/jatassi/SlipStream/issues/137) | planned |
| P-351 | HTTPS setting for the web app | `docs/Remaining-features.md`, `server-section.tsx` | not started | superseded by the certificate the Controller gets for the name the Relay Node forwards, from Let's Encrypt, another ACME CA or the Admin's own files, which serves the UI and portal over HTTPS through the relay. HTTPS on the home network stays out of scope | [Relay Node](https://github.com/jatassi/SlipStream/issues/177) | shipped |
| P-352 | Static binary | `docs/Production-Readiness-Checklist.md` | not started | kept | [Release build and native CI](https://github.com/jatassi/SlipStream/issues/126) | planned |
| P-353 | Code signing | `docs/Production-Readiness-Checklist.md` | not started | kept, as SignPath on Windows when granted and ad-hoc signing on macOS; notarization is excepted by the [maintainer's yes](https://github.com/jatassi/SlipStream/issues/93#issuecomment-6110331870) | [Packages and run modes](https://github.com/jatassi/SlipStream/issues/181) | planned |
| P-354 | Torznab and Newznab endpoint served by SlipStream | - | not started | out of scope | - | - |
| P-355 | Prowlarr Applications sync into SlipStream | `docs/Prowlarr-other-arr-integration.md` | not started | out of scope | - | - |

## Added in v2

| ID | Feature | v1 path | v1 state | v2 disposition | Covered by | Status |
|---|---|---|---|---|---|---|
| P-356 | Release blocklist with remove and blocklist from the queue | - | not started | kept, keyed by info hash across every Work, filled by release faults, Mark failed and Cancel with Also blocklist, and listed on Activity's Blocklist tab with Remove | [Manual search and grab](https://github.com/jatassi/SlipStream/issues/157) | shipped |
| P-357 | Proper and repack handling that triggers upgrades | - | not started | kept; the rule ships here, and S34 (Automatic search, Backlog search and RSS sync) triggers it on filled cells. The row moves when both land | [Release parsing and Custom Formats](https://github.com/jatassi/SlipStream/issues/148) | planned |
| P-358 | Custom formats engine | - | not started | kept | [Release parsing and Custom Formats](https://github.com/jatassi/SlipStream/issues/148) | shipped |
| P-359 | Docker images | - | not started | kept | [Packages and run modes](https://github.com/jatassi/SlipStream/issues/181) | planned |
| P-360 | Test-only music Content Type that proves the Content Type contract in the offline suite and never ships | - | not started | kept | [Content Type contract and the music test type](https://github.com/jatassi/SlipStream/issues/133) | planned |
| P-361 | Generic Torznab indexer that reads any Torznab feed, such as one Prowlarr or Jackett indexer | - | not started | kept | [Indexers and Trackers](https://github.com/jatassi/SlipStream/issues/151) | shipped |
| P-362 | Several Nodes in one install: Pairing by Join Code, Roles and Role Groups, the Nodes canvas and Roster | - | not started | kept | [Nodes, Pairing and Roles](https://github.com/jatassi/SlipStream/issues/140) | planned |
| P-363 | Transfers of finished files between Nodes with resume and bandwidth caps | - | not started | kept | [Transfers between Nodes](https://github.com/jatassi/SlipStream/issues/156) | shipped |
| P-364 | Site-specific indexers ported from Prowlarr's C# indexers | - | not started | kept | [Ported site indexers](https://github.com/jatassi/SlipStream/issues/152) | planned |
| P-365 | Playback report of which players transcoded, why, and which Target would have played | - | not started | kept | [Playback report](https://github.com/jatassi/SlipStream/issues/161) | shipped |
| P-366 | Member access to Media Servers from onboarding: Share on Plex, Jellyfin and Emby accounts | - | not started | kept | [Member access to Media Servers](https://github.com/jatassi/SlipStream/issues/168) | shipped |
| P-367 | Remux and added audio steps on downloads | - | not started | kept | [Remux and added audio on downloads](https://github.com/jatassi/SlipStream/issues/170) | shipped |
| P-368 | Subtitles: Providers, Wanted Languages, Timing sync against a Speech Map, Sidecars and Subtitle search | - | not started | kept | [Subtitles](https://github.com/jatassi/SlipStream/issues/171) | shipped |
| P-369 | Member subtitle reports per Item and language | - | not started | kept | [Subtitle reports](https://github.com/jatassi/SlipStream/issues/172) | shipped |
| P-370 | Moves of a Work to another root or a torrent to another Download Client | - | not started | kept | [Moves](https://github.com/jatassi/SlipStream/issues/173) | planned |
| P-371 | Handover of the Controller to another paired Node | - | not started | kept | [Handover](https://github.com/jatassi/SlipStream/issues/175) | shipped |
| P-372 | Import from v1 at first setup | - | not started | kept | [Import engine and import from v1](https://github.com/jatassi/SlipStream/issues/179) | shipped |
| P-373 | IPv6 direct reach that lets IPv6 replace the relay | - | not started | kept | [IPv6 direct reach](https://github.com/jatassi/SlipStream/issues/185) | shipped |
