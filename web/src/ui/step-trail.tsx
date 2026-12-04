import { StepTrail as KitStepTrail, type StepStatus } from "@jatassi/kit";
import type { ReactNode } from "react";

export type TrailStep = {
  label: string;
  state: StepStatus;
  /** Marks a waiting step as the one the work stands at, where the kit draws it like the steps ahead. */
  current?: boolean;
  meta?: ReactNode;
  /** Opens under a running or failed step. */
  detail?: ReactNode;
};

/** The steps of one piece of running work, for a focused view of it. Each label names its step once. */
export function StepTrail({ steps }: { steps: readonly TrailStep[] }) {
  return (
    <KitStepTrail
      steps={steps.map(({ label, state, current = false, meta, detail }) => ({
        id: label,
        label: current ? <span className="font-strong text-text">{label}</span> : label,
        status: state,
        ...(meta !== undefined && { meta }),
        ...(detail !== undefined && { detail }),
      }))}
    />
  );
}
