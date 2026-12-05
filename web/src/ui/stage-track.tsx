import { type Segment as KitSegment, StageTrack as KitStageTrack } from "@jatassi/kit/features";

import { definedWord } from "./defined";
import { Popover } from "./popover";
import { useShell } from "./shell-context";

export const stages = [
  "searching",
  "downloading",
  "transfer",
  "import",
  "conversion",
  "available",
] as const;

export type Stage = (typeof stages)[number];

export const stageLabel: { readonly [S in Stage]: string } = {
  searching: "Searching",
  downloading: "Downloading",
  transfer: "Transfer",
  import: "Import",
  conversion: "Conversion",
  available: "Available",
};

export type TrackProgress =
  | { kind: "running"; stage: Stage }
  | { kind: "failed"; stage: Stage }
  | { kind: "available" }
  | Adjusting;

/** An imported Grab's file being adjusted, or failing to be: Conversion past Import. */
export type Adjusting = { kind: "adjusting"; state: "current" | "failed" };

type Segment = "done" | "current" | "ahead" | "not-needed" | "failed";

/** The legend's swatch for a segment, in the kit track's own tones. */
const segmentLook: { readonly [S in Segment]: string } = {
  done: "bg-ink/50",
  current: "bg-ink/72",
  ahead: "bg-text/11",
  "not-needed": "ring-1 ring-line-float ring-inset",
  failed: "bg-bad",
};

const segmentWord: { readonly [S in Segment]: string } = {
  done: "Done",
  current: "In progress",
  ahead: "Not started",
  "not-needed": "Not needed",
  failed: "Failed",
};

const kitState = {
  done: "done",
  current: "current",
  ahead: "ahead",
  "not-needed": "skip",
  failed: "failed",
} as const satisfies { readonly [S in Segment]: KitSegment["state"] };

function segmentOf(stage: Stage, progress: TrackProgress, skipped: readonly Stage[]): Segment {
  if (skipped.includes(stage)) {
    return "not-needed";
  }
  if (progress.kind === "available") {
    return "done";
  }
  if (progress.kind === "adjusting") {
    return stage === "conversion" ? progress.state : "done";
  }
  const at = stages.indexOf(progress.stage);
  const index = stages.indexOf(stage);
  if (index < at) {
    return "done";
  }
  if (index > at) {
    return "ahead";
  }
  return progress.kind === "running" ? "current" : "failed";
}

function trackRole(title: string, progress: TrackProgress, skipped: readonly Stage[]) {
  if (progress.kind === "available") {
    return { role: "img", "aria-label": `${title} is Available` } as const;
  }
  if (progress.kind === "failed") {
    return {
      role: "img",
      "aria-label": `${title} failed at ${stageLabel[progress.stage]}`,
    } as const;
  }
  if (progress.kind === "adjusting") {
    return {
      role: "img",
      "aria-label": `${title} is Available. ${progress.state === "failed" ? "Adjusting its file failed." : "Its file is being adjusted."}`,
    } as const;
  }
  const needed = stages.filter((stage) => !skipped.includes(stage));
  return {
    role: "progressbar",
    "aria-label": `${stageLabel[progress.stage]} ${title}`,
    "aria-valuemin": 0,
    "aria-valuemax": needed.length,
    "aria-valuenow": needed.indexOf(progress.stage),
    "aria-valuetext": stageLabel[progress.stage],
  } as const;
}

const noSkips: readonly Stage[] = [];

/**
 * A job's track, one kit segment per stage, each with its stage and word as a
 * tip. A phone names the track's ends under it, so a skipped stage's outline
 * sits inside a journey that reads Searching to Available.
 */
export function StageTrack({
  title,
  progress,
  skipped = noSkips,
  labels = "none",
}: {
  title: string;
  progress: TrackProgress;
  skipped?: readonly Stage[];
  labels?: "none" | "ends";
}) {
  const phone = useShell() === "phone";
  const segments = stages.map((stage): KitSegment => {
    const segment = segmentOf(stage, progress, skipped);
    return {
      stop: stageLabel[stage],
      state: kitState[segment],
      progress: segment === "ahead" || segment === "not-needed" ? 0 : 1,
      waiting: false,
      tip: `${stageLabel[stage]} · ${segmentWord[segment]}`,
    };
  });
  return (
    <div className="inline-flex flex-col gap-1">
      <div {...trackRole(title, progress, skipped)} className="flex">
        <KitStageTrack segments={segments} />
      </div>
      {(phone || labels === "ends") && (
        <span aria-hidden="true" className="flex justify-between gap-3 text-small text-muted">
          <span>{stageLabel.searching}</span>
          <span>{stageLabel.available}</span>
        </span>
      )}
    </div>
  );
}

/** The six stops, each with its segment's look and its word for this track. */
function StageLegend({
  progress,
  skipped,
}: {
  progress: TrackProgress;
  skipped: readonly Stage[];
}) {
  return (
    <ul className="flex flex-col gap-2">
      {stages.map((stage) => {
        const segment = segmentOf(stage, progress, skipped);
        return (
          <li key={stage} className="flex items-center gap-3 text-small">
            <span className={`h-1 w-[22px] shrink-0 rounded-pill ${segmentLook[segment]}`} />
            <span className="flex-1 text-text">{stageLabel[stage]}</span>
            <span className="text-muted">{segmentWord[segment]}</span>
          </li>
        );
      })}
    </ul>
  );
}

/** A job's stage word over its track, which opens the track's legend on hover, tap and Enter. */
export function StageWord({
  word,
  title,
  progress,
  skipped = noSkips,
}: {
  word: string;
  title: string;
  progress: TrackProgress;
  skipped?: readonly Stage[];
}) {
  return (
    <Popover
      label={`Stages of ${title}`}
      opensOn="hover"
      trigger={
        <button type="button" className={`rounded-pill text-left ${definedWord}`}>
          {word}
        </button>
      }
    >
      <StageLegend progress={progress} skipped={skipped} />
    </Popover>
  );
}
