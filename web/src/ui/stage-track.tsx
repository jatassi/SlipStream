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
  | { kind: "available" };

type Segment = "done" | "current" | "ahead" | "not-needed" | "failed";

const segmentSize = "h-1 w-[22px] shrink-0 rounded-pill";

/** A segment's look, in the kit stage track's tones. */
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

function segmentOf(stage: Stage, progress: TrackProgress, skipped: readonly Stage[]): Segment {
  if (skipped.includes(stage)) {
    return "not-needed";
  }
  if (progress.kind === "available") {
    return "done";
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
 * A job's track, one segment per stage in the kit stage track's sizes and
 * tones. A phone names the track's ends under it, so a skipped stage's
 * outline sits inside a journey that reads Searching to Available.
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
  return (
    <div className="inline-flex flex-col gap-1">
      <div {...trackRole(title, progress, skipped)} className="flex gap-0.5">
        {stages.map((stage) => (
          <span
            key={stage}
            className={`${segmentSize} ${segmentLook[segmentOf(stage, progress, skipped)]}`}
          />
        ))}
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
            <span className={`${segmentSize} ${segmentLook[segment]}`} />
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
