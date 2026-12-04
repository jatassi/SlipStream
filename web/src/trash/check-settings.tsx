import { useListTasksSuspense } from "../api/gen/query/tasks/tasks";
import { TaskCadence } from "../tasks/task-cadence";
import { Tray } from "../ui/tray";

/** The check task's id, as the Tasks page lists it. */
export const checkTask = "trash-check";

/**
 * How SlipStream keeps up with TRaSH Guides: "TRaSH Guides check runs
 * every" through the check task. "Changes from TRaSH Guides" (trash.take)
 * and Check now join it here once GET /trash-guides carries that setting
 * and POST /trash-guides/check exists.
 */
export function CheckSettings() {
  const listed = useListTasksSuspense({
    query: {
      select: ({ groups }) =>
        groups.some((group) => group.tasks.some((task) => task.id === checkTask)),
    },
  }).data;
  if (!listed) {
    return null;
  }
  return (
    <Tray title="Checks">
      <TaskCadence task={checkTask} />
    </Tray>
  );
}
