import type { MediaserversChangeView, MediaserversChanges } from "../api/gen/model";

export const denChanges: MediaserversChangeView[] = [
  {
    id: "0199f3c1-3333-7000-8000-000000000004",
    kind: "added",
    path: "The Long Field (2019)/The Long Field (2019) WEBDL-1080p.mkv",
    state: "due",
    step: "none",
    lost: [],
    createdAt: "2026-11-14T09:25:00Z",
    attempts: 0,
    words: "This change is waiting to be sent.",
  },
  {
    id: "0199f3c1-3333-7000-8000-000000000003",
    kind: "removed",
    path: "Night Train (2018)/Night Train (2018) DVD.mkv",
    state: "due",
    step: "none",
    lost: [],
    createdAt: "2026-11-14T09:20:00Z",
    attempts: 2,
    words: "Den Jellyfin responded with status 500. SlipStream retries automatically.",
    problem: { reason: "failed", detail: "status 500" },
  },
  {
    id: "0199f3c1-3333-7000-8000-000000000002",
    kind: "moved",
    path: "The Quiet Orchard (2021)/The Quiet Orchard (2021) Bluray-1080p.mkv",
    fromPath: "The Quiet Orchard (2021)/The Quiet Orchard.mkv",
    state: "sent",
    step: "restored",
    result: "accepted",
    lost: ["play_count", "last_played"],
    createdAt: "2026-11-14T09:10:00Z",
    sentAt: "2026-11-14T09:13:00Z",
    attempts: 1,
    words: "Sent the rename. Lost: play count, last played.",
  },
  {
    id: "0199f3c1-3333-7000-8000-000000000001",
    kind: "added",
    path: "The Quiet Orchard (2021)/The Quiet Orchard.mkv",
    state: "sent",
    step: "none",
    result: "accepted",
    lost: [],
    createdAt: "2026-11-14T09:00:00Z",
    sentAt: "2026-11-14T09:00:10Z",
    attempts: 1,
    words: "Sent the new file.",
  },
];

/** Den Jellyfin's one page of changes: one failing and one waiting. */
export const denChangesPage: MediaserversChanges = { changes: denChanges, waiting: 1, failing: 1 };
