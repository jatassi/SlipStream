import { useState } from "react";

import type { UpdatesViewActionsItem } from "../../api/gen/model";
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

/** Check now, Update now, Cancel and Roll back, each only while GET /updates offers it. */
export function Actions({ actions }: { actions: readonly UpdatesViewActionsItem[] }) {
  const check = useAttempt(checkForUpdates);
  const cancel = useAttempt(cancelUpdate);
  const offered = new Set(actions);
  return (
    <div className="flex flex-col items-start gap-2">
      {check.failure}
      {cancel.failure}
      <div className="flex flex-wrap gap-2">
        {offered.has("install") && <UpdateNow />}
        {offered.has("cancel") && (
          <Button busy={cancel.busy} onClick={cancel.run}>
            Cancel update
          </Button>
        )}
        {offered.has("rollBack") && <RollBack />}
        {offered.has("check") && (
          <Button busy={check.busy} onClick={check.run}>
            Check now
          </Button>
        )}
      </div>
    </div>
  );
}
