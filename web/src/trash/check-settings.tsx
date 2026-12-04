import { useQueryClient } from "@tanstack/react-query";

import type { TrashStatus } from "../api/gen/model";
import { useListTasksSuspense } from "../api/gen/query/tasks/tasks";
import { checkTrashGuides, updateTrashSettings } from "../api/gen/query/trash/trash";
import { adoptTrashStatus } from "../live/adopt-trash-status";
import { type Attempt, useAttempt } from "../targets/attempt";
import { Button } from "../ui/button";
import { SettingField, SettingGroup } from "../ui/setting-field";
import { toast } from "../ui/toast";
import { Tray } from "../ui/tray";

/** The check task's id, as the Tasks page lists it. */
export const checkTask = "trash-check";

/** Check now: it starts the check, or says why it can't. */
export function useCheckNow(): Attempt {
  return useAttempt(async () => {
    await checkTrashGuides();
    toast("Checking TRaSH Guides.");
  });
}

/**
 * How SlipStream keeps up with TRaSH Guides: "Changes from TRaSH Guides"
 * and "TRaSH Guides check runs every", with Check now while the check is
 * listed and the lead doesn't already offer it.
 */
export function CheckSettings({ status, offered }: { status: TrashStatus; offered: boolean }) {
  const queryClient = useQueryClient();
  const listed = useListTasksSuspense({
    query: {
      select: ({ groups }) =>
        groups.some((group) => group.tasks.some((task) => task.id === checkTask)),
    },
  }).data;
  const check = useCheckNow();
  const save = (key: string) => async (value: unknown) => {
    adoptTrashStatus(queryClient, await updateTrashSettings({ values: { [key]: value } }));
  };
  return (
    <Tray
      title="Checks"
      action={
        listed && !offered ? (
          <Button size="small" busy={check.busy} onClick={check.run}>
            Check now
          </Button>
        ) : undefined
      }
    >
      <div className="flex flex-col gap-3">
        {check.failure}
        <SettingGroup>
          {status.settings.map((field) => (
            <SettingField key={field.key} field={field} onSave={save(field.key)} />
          ))}
        </SettingGroup>
      </div>
    </Tray>
  );
}
