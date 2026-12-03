import { useState } from "react";

import { sentenceOf } from "../api/errors";
import type { HandoverProgress, HandoverProgressSide } from "../api/gen/model";
import { abandonHandover, cancelHandover } from "../api/gen/query/handover/handover";
import { Button } from "../ui/button";
import { ConfirmDialog } from "../ui/confirm-dialog";
import { SignalLine } from "../ui/signal-line";

type Pair = { readonly self: string; readonly peer: string; readonly side: HandoverProgressSide };

const actionOf = ({ self, side }: Pair) =>
  side === "sender" ? `Make ${self} the Controller again` : `Make ${self} the Controller now`;

/** Finish the change without the other machine, on the Admin's word that it's off for good. */
export function AbandonDialog(pair: Pair) {
  const { peer } = pair;
  const [open, setOpen] = useState(false);
  const action = actionOf(pair);
  return (
    <>
      <div>
        <Button
          look="fail"
          onClick={() => {
            setOpen(true);
          }}
        >
          {`${action}…`}
        </Button>
      </div>
      <ConfirmDialog
        title={`${action}?`}
        confirmLabel={action}
        look="fail"
        typed={{ label: `Type "${peer} is off" to confirm`, value: `${peer} is off` }}
        open={open}
        onOpenChange={setOpen}
        onConfirm={(typed) => abandonHandover({ typed })}
      >
        <p>
          {`Only do this if ${peer} is off and won't start again. If ${peer} starts later as the Controller, you'd have two.`}
        </p>
      </ConfirmDialog>
    </>
  );
}

/** Stop the change before the commit and put everything back as it was. */
export function Cancel() {
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<string>();
  const cancel = async () => {
    setBusy(true);
    setFailure(undefined);
    try {
      await cancelHandover();
    } catch (error) {
      setFailure(sentenceOf(error));
      setBusy(false);
    }
  };
  return (
    <div className="flex flex-col items-start gap-2">
      <Button busy={busy} onClick={() => void cancel()}>
        Cancel
      </Button>
      {failure === undefined ? null : (
        <SignalLine tone="fail" announce>
          {failure}
        </SignalLine>
      )}
    </div>
  );
}

// nas, paused after the commit, with home out of reach for the whole wait.
export function TakeOver({ progress: { self, peer } }: { progress: HandoverProgress }) {
  return (
    <>
      <p className="text-text">
        {`${peer} stopped after it started making ${self} the Controller. If ${peer} is gone for good, make ${self} the Controller now.`}
      </p>
      <AbandonDialog self={self} peer={peer} side="receiver" />
    </>
  );
}
