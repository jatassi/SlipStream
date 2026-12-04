import { StepFooter } from "./frame";
import type { StepBodyProps } from "./screens";

/** First-run setup's TRaSH Guides step until its rows land: Continue and Skip change nothing. */
export function TrashStep({ nav }: StepBodyProps) {
  return (
    <>
      <p>You can add Targets from TRaSH Guides later in Settings.</p>
      <StepFooter nav={nav} />
    </>
  );
}
