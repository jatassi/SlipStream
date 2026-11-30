import { useId, useState } from "react";

import type {
  UpdatesRollbackReason,
  UpdatesView,
  UpdatesViewActionsItem,
} from "../../api/gen/model";
import { cancelUpdate, checkForUpdates } from "../../api/gen/query/updates/updates";
import { useAttempt } from "../../targets/attempt";
import { Button } from "../../ui/button";
import { RollbackDialog } from "./rollback-dialog";
import { UpdateNowDialog } from "./update-now-dialog";

function UpdateNow() {
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button
        look="primary"
        onClick={() => {
          setOpen(true);
        }}
      >
        Update now
      </Button>
      <UpdateNowDialog open={open} onOpenChange={setOpen} />
    </>
  );
}

function RollBack() {
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button
        onClick={() => {
          setOpen(true);
        }}
      >
        Roll back
      </Button>
      <RollbackDialog open={open} onOpenChange={setOpen} />
    </>
  );
}

// Only the reasons that follow an update on this Controller show Roll back
// disabled. A fresh install, a Docker Controller and a development build
// never had a version here to go back to.
const unavailableWords: Partial<Record<UpdatesRollbackReason, (current: string) => string>> = {
  backupDeleted: (current) =>
    `The Backup taken before the update to ${current} was deleted. To keep Roll back available longer next time, raise Keep the newest Backups taken before updates and restores in Settings > Backups.`,
  filesMissing: (current) =>
    `SlipStream no longer has the files of the version before ${current}. Roll back isn't available.`,
  controllerChanged: () =>
    "This Node became the Controller after the update. Roll back isn't available.",
};

function unavailable({ rollback, current }: Pick<UpdatesView, "rollback" | "current">) {
  return rollback.state === "unavailable" && current !== null
    ? unavailableWords[rollback.reason]?.(current)
    : undefined;
}

/** Check now, Update now, Cancel and Roll back while GET /updates offers each, and Roll back disabled with its reason after an update it can't undo. */
export function Actions({
  actions,
  rollback,
  current,
  run,
}: Pick<UpdatesView, "rollback" | "current" | "run"> & {
  actions: readonly UpdatesViewActionsItem[];
}) {
  const check = useAttempt(checkForUpdates);
  const cancel = useAttempt(cancelUpdate);
  const offered = new Set(actions);
  const why = unavailable({ rollback, current });
  const whyId = useId();
  return (
    <div className="flex flex-col items-start gap-2">
      {check.failure}
      {cancel.failure}
      <div className="flex flex-wrap gap-2">
        {offered.has("install") && <UpdateNow />}
        {offered.has("cancel") && (
          <Button busy={cancel.busy} onClick={cancel.run}>
            {run?.cause === "rollback" ? "Cancel rollback" : "Cancel update"}
          </Button>
        )}
        {offered.has("rollBack") && <RollBack />}
        {why !== undefined && (
          <Button disabled aria-describedby={whyId}>
            Roll back
          </Button>
        )}
        {offered.has("check") && (
          <Button busy={check.busy} onClick={check.run}>
            Check now
          </Button>
        )}
      </div>
      {why !== undefined && (
        <p id={whyId} className="text-ink-2">
          {why}
        </p>
      )}
    </div>
  );
}
