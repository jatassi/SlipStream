import { useRouter } from "@tanstack/react-router";
import { type ReactElement, useState } from "react";

import type { TrashMark } from "../api/gen/model";
import { chooseTrashReviews, stopTrashTracking } from "../api/gen/query/trash/trash";
import { useImpactSheet } from "../targets/impact-sheet";
import { ConfirmDialog } from "../ui/confirm-dialog";
import { toast } from "../ui/toast";
import { resetWords } from "./words";

type Asking = { readonly kind: "reset" | "own"; readonly mark: TrashMark };

function Dialogs({
  asking,
  onClose,
  onReset,
  onOwn,
}: {
  asking: Asking | undefined;
  onClose: () => void;
  onReset: (mark: TrashMark) => Promise<unknown> | undefined;
  onOwn: (mark: TrashMark) => Promise<unknown>;
}) {
  const close = (open: boolean) => {
    if (!open) {
      onClose();
    }
  };
  const name = asking?.mark.name ?? "";
  return (
    <>
      <ConfirmDialog
        title={`Reset ${name} to TRaSH Guides?`}
        confirmLabel="Reset to TRaSH Guides"
        open={asking?.kind === "reset"}
        onOpenChange={close}
        onConfirm={() => (asking === undefined ? undefined : onReset(asking.mark))}
      >
        <p>{resetWords(name, asking?.mark.changedHere.length ?? 0)}</p>
      </ConfirmDialog>
      <ConfirmDialog
        title={`Keep ${name} as your own?`}
        confirmLabel="Keep as my own"
        open={asking?.kind === "own"}
        onOpenChange={close}
        onConfirm={() => (asking === undefined ? undefined : onOwn(asking.mark))}
      >
        <p>SlipStream stops updating it from TRaSH Guides and leaves it as it is.</p>
      </ConfirmDialog>
    </>
  );
}

/**
 * Reset to TRaSH Guides and Keep as my own for any tracked thing, each
 * behind its confirmation. Reset saves through the Impact sheet, since it
 * may change what Works want.
 */
export function useTrackedActions(): {
  readonly reset: (mark: TrashMark) => void;
  readonly own: (mark: TrashMark) => void;
  readonly dialogs: ReactElement;
} {
  const [asking, setAsking] = useState<Asking>();
  const router = useRouter();
  const impact = useImpactSheet();
  const confirmReset = (mark: TrashMark) =>
    impact.save({
      title: `Reset ${mark.name}`,
      action: "Reset",
      run: (changing) =>
        chooseTrashReviews({ choices: [{ tracking: mark.id, choice: "reset" }] }, changing),
      done: () => {
        toast(`Reset ${mark.name} to TRaSH Guides.`);
      },
    });
  const confirmOwn = async (mark: TrashMark) => {
    await stopTrashTracking(mark.id);
    toast(`SlipStream no longer updates ${mark.name} from TRaSH Guides.`);
    await router.invalidate();
  };
  return {
    reset: (mark) => {
      setAsking({ kind: "reset", mark });
    },
    own: (mark) => {
      setAsking({ kind: "own", mark });
    },
    dialogs: (
      <>
        <Dialogs
          asking={asking}
          onClose={() => {
            setAsking(undefined);
          }}
          onReset={confirmReset}
          onOwn={confirmOwn}
        />
        {impact.sheet}
      </>
    ),
  };
}
