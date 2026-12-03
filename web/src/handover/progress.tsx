import type { ReactNode } from "react";

import type { HandoverProgress as Progress, HandoverProgressStage } from "../api/gen/model";
import { useGetHandoverSuspense } from "../api/gen/query/handover/handover";
import { bytes } from "../format";
import { useClockValue } from "../ui/clock";
import { ProgressBar, percentOf } from "../ui/progress";
import { StepTrail, type TrailStep } from "../ui/step-trail";
import { AbandonDialog, Cancel, TakeOver } from "./abandon-dialog";
import { aboutWords, progressLead, stepWords } from "./words";

const pollMs = 1000;

const copying = 2;
const starting = 3;
const restarting = 4;

/** The step each stage is on, and whether it failed there. */
const places: { readonly [S in HandoverProgressStage]: { at: number; failed?: true } } = {
  pausing: { at: 0 },
  freezing: { at: 1 },
  shipping: { at: copying },
  committed: { at: starting },
  "stepping-down": { at: restarting },
  aborted: { at: copying, failed: true },
  abandoned: { at: starting, failed: true },
  receiving: { at: copying },
  staged: { at: starting },
  swapping: { at: starting },
  swapped: { at: starting },
  going: { at: restarting },
  "swapping-back": { at: starting, failed: true },
};

const cancelable: ReadonlySet<HandoverProgressStage> = new Set(["pausing", "freezing", "shipping"]);

const placeOf = ({ stage, reason }: Progress) =>
  stage === "aborted" && reason === "backup_failed" ? { at: 1, failed: true } : places[stage];

const targetOf = ({ self, peer, side }: Progress) => (side === "sender" ? peer : self);

function stepsOf(progress: Progress, detail: ReactNode): TrailStep[] {
  const { at, failed } = placeOf(progress);
  const running = failed === true ? "failed" : "running";
  return stepWords({ self: progress.self, target: targetOf(progress) }).map((label, index) => {
    if (index < at) {
      return { label, state: "done" };
    }
    if (index > at) {
      return { label, state: "waiting" };
    }
    return detail === null ? { label, state: running } : { label, state: running, detail };
  });
}

function Copying({ progress }: { progress: Progress }) {
  const { sent = 0, total = 0, leftSeconds = 0 } = progress;
  // The shipped archive differs from the stored Backup by its index, so 100 waits for the check.
  const percent = Math.min(99, percentOf(sent, total, 0));
  return (
    <div className="flex flex-col gap-3">
      <p>{progressLead({ target: progress.peer, percent, leftSeconds })}</p>
      <ProgressBar
        label={stepWords({ self: progress.self, target: progress.peer })[copying]}
        value={percent}
        motion="live"
        reading={`${bytes(sent)} of ${bytes(total)}`}
      />
    </div>
  );
}

function Waiting({ progress }: { progress: Progress }) {
  const { peer, self, abandon } = progress;
  const length = useClockValue("second", (now) =>
    aboutWords((now.getTime() - Date.parse(abandon.since)) / 1000),
  );
  if (!abandon.offered) {
    return (
      <p>{`${self} is waiting for ${peer} to start as the Controller. Keep both machines on.`}</p>
    );
  }
  return (
    <div className="flex flex-col gap-3">
      <p>{`${peer} hasn't started as the Controller for ${length}. If ${peer} is gone for good, make ${self} the Controller again.`}</p>
      <AbandonDialog self={self} peer={peer} side="sender" />
    </div>
  );
}

function detailOf(progress: Progress): ReactNode {
  if (progress.side === "receiver") {
    return null;
  }
  if (progress.stage === "shipping") {
    return <Copying progress={progress} />;
  }
  return progress.stage === "committed" ? <Waiting progress={progress} /> : null;
}

/** The change's steps as this machine sees them, and Cancel until the commit. */
export function HandoverProgress() {
  const { data: progress } = useGetHandoverSuspense({
    query: { refetchInterval: pollMs, retry: false },
  });
  const cancels = cancelable.has(progress.stage);
  if (progress.side === "receiver" && progress.abandon.offered) {
    return <TakeOver progress={progress} />;
  }
  return (
    <>
      <StepTrail steps={stepsOf(progress, detailOf(progress))} />
      {cancels ? <Cancel /> : null}
    </>
  );
}
