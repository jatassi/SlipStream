import type { StatusMark, TermsFor, Tone } from "../ui/state-marks";
import type { Row, State } from "./model";

export const torrentTerms = {
  removing: {
    word: "Removing",
    icon: "trash",
    tone: "wait",
    definition: "SlipStream is removing the torrent from its torrent client.",
  },
  failed: { word: "Failed", icon: "alert", tone: "info" },
  "tracker-error": {
    word: "Tracker error",
    icon: "unlink",
    tone: "info",
    definition: "None of the torrent's trackers is working, so it can't find new peers.",
  },
  paused: {
    word: "Paused",
    icon: "pause",
    tone: "wait",
    definition: "The torrent is stopped and doesn't download or upload until it resumes.",
  },
  checking: {
    word: "Checking",
    icon: "file-search",
    tone: "info",
    definition: "The torrent client is checking the files on disk against the torrent's pieces.",
  },
  queued: {
    word: "Queued",
    icon: "queue",
    tone: "wait",
    definition: "The torrent is in line and starts once its turn comes.",
  },
  stalled: {
    word: "Stalled",
    icon: "pending",
    tone: "info",
    definition: "The torrent is incomplete, and no peer is sending it data.",
  },
  downloading: { word: "Downloading", icon: "download", tone: "run" },
  seeding: {
    word: "Seeding",
    icon: "upload",
    tone: "info",
    definition: "The torrent is complete and uploads to other peers.",
  },
} as const satisfies TermsFor<State, Exclude<Tone, "bad" | "warn">, "failed" | "downloading">;

const signals = { none: undefined, warning: "warn", failure: "bad" } as const;

/** The row's state mark, raised to the warn or fail chip by the server's severity. */
export function torrentMark(row: Row): StatusMark {
  const term = torrentTerms[row.state];
  const signal = signals[row.severity];
  return signal === undefined ? term : { ...term, tone: signal };
}
