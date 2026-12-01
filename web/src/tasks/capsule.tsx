import type { TasksOpenRun } from "../api/gen/model";
import { Data } from "../ui/data";
import { LiveDot } from "../ui/live-chip";
import { Popover } from "../ui/popover";
import { ProgressBar, percentOf } from "../ui/progress";
import { RunningPanel, runMeterLabel, useVisibleRuns } from "./running";

const capsuleLabel = (top: TasksOpenRun, count: number): string =>
  count === 1
    ? `1 task running: ${top.name}`
    : `${count} tasks running: ${top.name} and ${count - 1} more`;

export function TasksCapsule() {
  const runs = useVisibleRuns();
  const [top] = runs;
  if (top === undefined) {
    return null;
  }
  return (
    <Popover
      label="Running tasks"
      trigger={
        <button
          type="button"
          aria-label={capsuleLabel(top, runs.length)}
          className="flex h-8 max-w-72 min-w-0 items-center gap-2.5 rounded-pill bg-btn2 pr-3.5 pl-3 text-body text-muted ring-1 ring-line ring-inset transition-colors duration-(--t-state) hover:bg-btn2h hover:text-text data-popup-open:bg-btn2h data-popup-open:text-text"
        >
          <LiveDot />
          <Data className="shrink-0 text-text">{runs.length}</Data>
          <span className="min-w-0 truncate">{top.name}</span>
          <span className="w-12 shrink-0">
            <ProgressBar
              label={runMeterLabel(top)}
              value={percentOf(top.done, top.total, 0)}
              motion="settled"
            />
          </span>
        </button>
      }
    >
      <RunningPanel runs={runs} />
    </Popover>
  );
}
