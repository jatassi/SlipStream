import { useSuspenseInfiniteQuery } from "@tanstack/react-query";

import type {
  MediaserversChanges as Changes,
  MediaserversServerView as Server,
} from "../../api/gen/model";
import { countWords } from "../../format";
import { Button } from "../../ui/button";
import { Empty } from "../../ui/empty";
import { List } from "../../ui/list";
import { SignalLine } from "../../ui/signal-line";
import { ChangeRow } from "./change-row";
import { changesQuery } from "./changes-query";

const noun = { one: "change", many: "changes" };

const are = (count: number) => (count === 1 ? "is" : "are");

/** What every change of the server adds up to: everything sent, some waiting, or some failing. */
function Summary({ server, counts: { failing, waiting } }: { server: Server; counts: Changes }) {
  if (failing > 0) {
    const more = waiting === 0 ? "" : ` ${waiting} more ${are(waiting)} waiting.`;
    return (
      <SignalLine tone="fail">{`${countWords(failing, noun)} couldn't be sent to ${server.name}. SlipStream retries automatically.${more}`}</SignalLine>
    );
  }
  if (waiting > 0) {
    return (
      <p className="text-pretty text-text">
        {`${countWords(waiting, noun)} ${are(waiting)} waiting to be sent to ${server.name}.`}
      </p>
    );
  }
  return <SignalLine tone="ok">{`Every recent change reached ${server.name}.`}</SignalLine>;
}

/** The server's recent changes: what each sent or waits for, and what a rename couldn't carry. */
export function ChangesTab({ server }: { server: Server }) {
  const { data, hasNextPage, fetchNextPage, isFetchingNextPage } = useSuspenseInfiniteQuery(
    changesQuery(server.id),
  );
  const [first] = data.pages;
  const changes = data.pages.flatMap((page) => page.changes);
  if (first === undefined || changes.length === 0) {
    return (
      <Empty look="sheet">
        {`No changes yet. SlipStream sends ${server.name} a change each time a file in a mapped root is added, replaced, renamed or removed.`}
      </Empty>
    );
  }
  return (
    <div className="flex flex-col gap-4">
      <Summary server={server} counts={first} />
      <List label={`Changes on ${server.name}`}>
        {changes.map((change) => (
          <ChangeRow key={change.id} change={change} />
        ))}
      </List>
      {hasNextPage && (
        <div>
          <Button
            busy={isFetchingNextPage}
            onClick={() => {
              void fetchNextPage();
            }}
          >
            Show older changes
          </Button>
        </div>
      )}
    </div>
  );
}
