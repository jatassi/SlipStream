import { useState } from "react";

import type { PatchIntakeRunInputBody } from "../../api/gen/model";
import { refusalOf } from "../../targets/attempt";
import { SignalLine } from "../../ui/signal-line";

/** Saves the run's mappings; the run and its rows arrive with intake.changed. */
export type Patch = (body: PatchIntakeRunInputBody) => Promise<unknown>;

/** A section's saves, with the last refusal to show under it. */
export function useSaving(patch: Patch) {
  const [failure, setFailure] = useState<string>();
  const save = async (body: PatchIntakeRunInputBody) => {
    setFailure(undefined);
    try {
      await patch(body);
    } catch (error) {
      setFailure(refusalOf(error));
    }
  };
  return { failure, save };
}

export function Failure({ failure }: { failure: string | undefined }) {
  return failure === undefined ? null : (
    <SignalLine tone="fail" announce>
      {failure}
    </SignalLine>
  );
}
