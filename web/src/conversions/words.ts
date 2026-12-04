import type {
  ConversionsConversionRow,
  ConversionsConversionRowLane,
  ConversionsConversionRowStage,
  ConversionsCounts,
  ConversionsWait,
  ConversionsWaitCause,
  ConversionsWaitCode,
} from "../api/gen/model";
import { bytes } from "../format";
import { ordinal } from "../torrents/model";
import type { Clock } from "../ui/clock";
import type { StatusPart } from "../ui/status-sentence";
import type { TermsFor } from "../ui/state-marks";
import { whenWords } from "../ui/time-words";

export const stageTerms = {
  queued: {
    word: "Waiting",
    icon: "queue",
    tone: "wait",
    definition: "The Conversion is in line and starts once a Node can run it.",
  },
  copying: {
    word: "Copying",
    icon: "copy",
    tone: "info",
    definition: "SlipStream is copying the source file to the Node that converts it.",
  },
  ready: {
    word: "Ready",
    icon: "queue",
    tone: "info",
    definition: "The source file is on the Node, and the Conversion starts when the Node has room.",
  },
  running: { word: "Converting", icon: "convert", tone: "run" },
  paused: {
    word: "Paused",
    icon: "pause",
    tone: "wait",
    definition: "The Conversion is paused while a Media Server re-encodes video on the same Node.",
  },
  checking: {
    word: "Checking",
    icon: "file-search",
    tone: "info",
    definition: "SlipStream is checking that the new file is as long as the source and plays.",
  },
  returning: {
    word: "Copying back",
    icon: "file-export",
    tone: "info",
    definition: "SlipStream is copying the new file to the Node that stores the library.",
  },
  landing: {
    word: "Importing",
    icon: "file-import",
    tone: "info",
    definition: "SlipStream is importing the new file into the library.",
  },
  done: { word: "Done", icon: "check", tone: "ok" },
  failed: { word: "Failed", icon: "alert", tone: "bad" },
  canceled: { word: "Canceled", icon: "close", tone: "wait" },
} as const satisfies TermsFor<
  ConversionsConversionRowStage,
  "wait" | "info" | "run" | "bad" | "ok",
  "running" | "done" | "failed" | "canceled"
>;

export const laneHeadings: { readonly [L in ConversionsConversionRowLane]: string } = {
  moved_up: "Moved up",
  new: "New",
  upgrade: "After an upgrade",
  backfill: "Backfill",
};

const nodeOf = (wait: ConversionsWait) => wait.node?.name ?? "the Node";

const listed = new Intl.ListFormat("en", { type: "conjunction" });

/** "Living room Plex transcodes" or "Living room Plex and Den Jellyfin transcode". */
export const transcodingWords = (servers: readonly string[]): string =>
  `${listed.format(servers)} ${servers.length === 1 ? "transcodes" : "transcode"}`;

export const pausedWords = (servers: readonly string[], node: string): string =>
  `Paused while ${transcodingWords(servers)} on ${node}.`;

/** One Conversion's words for why no Node runs it, one per cause. */
export const causeWords: {
  readonly [C in ConversionsWaitCause]: (node: string, row: ConversionsConversionRow) => string;
} = {
  no_role: () => "No Node has the Converting Role. Give one the Role on the Nodes page.",
  none_online: () => "No Node with the Converting Role is online. It starts when one is back.",
  no_holder: () =>
    "No Node with the Converting Role is ready to convert. It starts when one is ready.",
  lapsed: (node) => `${node} is offline. It starts when ${node} is back.`,
  runs_elsewhere: (node, row) =>
    `${row.target.name} runs only on ${node}, which can't convert this now. It starts when ${node} can, or change Run on for ${row.target.name}.`,
  pinned_elsewhere: (node) =>
    `It's set to run again on ${node}, which can't convert this now. It starts when ${node} can.`,
  failed_here: (node) =>
    `It already failed on ${node}, and no other Node can convert it. It starts when another Node can.`,
  untested: (node) =>
    `${node} hasn't tested this kind of video yet. It starts after ${node}'s test run.`,
  test_failed: (node) =>
    `${node}'s test run for this kind of video failed. Rerun the test run on ${node}.`,
  retesting: (node) => `${node} is rerunning its test runs. It starts once they pass.`,
  proof_lost: (node) =>
    `${node}'s test run failed after its driver changed. Rerun the test run on ${node}.`,
  processor_off: (node) =>
    `Only the processor can convert this. Turn on Use the processor when no GPU can in ${node}'s Converting settings.`,
};

const startWords = (row: ConversionsConversionRow, clock: Clock) =>
  row.start === null ? "" : ` It should start ${whenWords(row.start, "at", clock)}`;

/** Why a Conversion hasn't started, keyed by the wire's codes so a new one needs words. */
export const waitWords: {
  readonly [W in ConversionsWaitCode]: (
    wait: ConversionsWait,
    row: ConversionsConversionRow,
    clock: Clock,
  ) => string;
} = {
  in_line: (wait, row, clock) => {
    const start = startWords(row, clock);
    const place = `${ordinal(wait.place ?? 1)} in line`;
    if (start !== "") {
      return `${place}.${start} on ${nodeOf(wait)}.`;
    }
    return wait.node === undefined ? `${place}.` : `${place} on ${wait.node.name}.`;
  },
  hours: (wait, _row, clock) =>
    wait.until === undefined
      ? `Waiting until ${nodeOf(wait)} starts Conversions again.`
      : `Waiting ${whenWords(wait.until, "until", clock)}, when ${nodeOf(wait)} starts Conversions again.`,
  room: (wait) =>
    `Waiting for room on ${nodeOf(wait)}, which has ${bytes(wait.free ?? 0)} free of the ${bytes(wait.need ?? 0)} this needs.`,
  copying: (wait) => `Copying the source to ${nodeOf(wait)}.`,
  away: (wait) => `Waiting for ${nodeOf(wait)}, which is offline.`,
  download: (wait, _row, clock) =>
    `Waiting for a download${wait.until === undefined ? "" : ` ${whenWords(wait.until, "until", clock)}`}. Then SlipStream makes it from ${wait.sourceTarget ?? "its source"}.`,
  testing: (wait) => `Waiting for ${nodeOf(wait)} to finish a test run.`,
  transcode: (wait) => pausedWords(wait.servers ?? [], nodeOf(wait)),
  no_node: (wait, row) =>
    wait.cause === undefined
      ? "No Node can convert this now."
      : causeWords[wait.cause](nodeOf(wait), row),
  no_source: (wait) => `Waiting for the ${wait.sourceTarget ?? "source"} file.`,
  source_steps: (_wait, row) => `Waiting for the ${row.source.target} file to be adjusted.`,
  moving: (_wait, row) => `Waiting for ${row.work.title}'s Move to finish.`,
  playing: (wait, row) =>
    `Waiting for ${wait.plays === 1 ? "1 play" : `${String(wait.plays ?? 1)} plays`} of ${row.work.title} to end.`,
};

const rowWait = (row: ConversionsConversionRow, clock: Clock): string =>
  row.wait === null ? "" : waitWords[row.wait.code](row.wait, row, clock);

/** "Adjusting the 2160p HDR file", or "720p mobile from 2160p HDR". */
export const doingWords = (row: ConversionsConversionRow): string =>
  row.action === "adjust"
    ? `Adjusting the ${row.target.name} file`
    : `${row.target.name} from ${row.source.target}`;

export function waitingLine(row: ConversionsConversionRow, clock: Clock): string {
  const on = row.node === null ? "" : ` on ${row.node.name}`;
  const finish =
    row.finish === null ? "" : ` It should finish ${whenWords(row.finish, "at", clock)}.`;
  return `${doingWords(row)}${on} · ${rowWait(row, clock)}${finish}`;
}

export const attentionAnchor = "needs-attention";

/** The tab's opening sentence, its counts in the order the spec reads them. */
export function sentenceParts(counts: ConversionsCounts, clock: Clock): StatusPart[] {
  const { converting, paused, waiting, failed, clearsAt } = counts;
  if (converting + paused + waiting + failed === 0) {
    return [{ kind: "plain", text: "Nothing to convert." }];
  }
  const queue = [
    converting > 0 && `${converting} converting`,
    paused > 0 && `${paused} paused`,
    waiting > 0 && `${waiting} waiting`,
  ].filter((part) => part !== false);
  const clears =
    clearsAt === null ? "" : ` The queue should clear ${whenWords(clearsAt, "at", clock)}.`;
  return [
    ...(failed > 0
      ? [
          {
            kind: "failure",
            text: `${failed} ${failed === 1 ? "Conversion" : "Conversions"} failed and ${failed === 1 ? "needs" : "need"} attention.`,
            href: `#${attentionAnchor}`,
          } as const,
        ]
      : []),
    ...(queue.length > 0
      ? [
          {
            kind: converting > 0 ? "live" : "plain",
            text: `${queue.join(", ")}.${clears}`,
          } as const,
        ]
      : []),
  ];
}
