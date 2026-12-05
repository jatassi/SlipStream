import { useListNotificationConnectionsSuspense } from "../api/gen/query/notifications/notifications";
import { useClock } from "../ui/clock";
import { Empty } from "../ui/empty";
import { Tray } from "../ui/tray";
import { useAdminScope } from "./admin-scope";
import { ConnectionList } from "./connection-list";
import { AddConnectionButton } from "./connection-sheet";
import { sectionSentence } from "./words";

/** The lead sentence, then each connection with Add. */
export function ConnectionsSection() {
  const { connections } = useListNotificationConnectionsSuspense().data;
  const scope = useAdminScope();
  const clock = useClock();
  const sentence = sectionSentence(connections, scope.providers, clock);
  return (
    <Tray
      title="Connections"
      count={connections.length}
      action={<AddConnectionButton scope={scope} />}
    >
      {connections.length === 0 ? (
        <Empty look="sheet">{sentence}</Empty>
      ) : (
        <div className="flex flex-col gap-3">
          <p className="text-text text-pretty">{sentence}</p>
          <ConnectionList scope={scope} connections={connections} clock={clock} />
        </div>
      )}
    </Tray>
  );
}
