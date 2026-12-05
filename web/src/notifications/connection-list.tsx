import { useId } from "react";

import type { Clock } from "../ui/clock";
import { SignalLine } from "../ui/signal-line";
import type { ConnectionScope, SavedConnection } from "./connection-scope";
import { EditConnectionButton } from "./connection-sheet";
import { DeleteConnectionButton } from "./delete-connection";
import { givenUpNote, providerOf, statusLine } from "./words";

const rowLook =
  "relative flex flex-col gap-2 px-4 py-3 not-first:before:absolute not-first:before:inset-x-0 not-first:before:top-0 not-first:before:h-px not-first:before:bg-line phone:not-first:before:left-4";

function StatusWords({ connection, clock }: { connection: SavedConnection; clock: Clock }) {
  const { level, text } = statusLine(connection, clock);
  return level === "plain" ? (
    <p className="text-muted">{text}</p>
  ) : (
    <SignalLine tone={level}>{text}</SignalLine>
  );
}

/** A connection's row: its name and provider, whether it is sending, then Edit and Delete. */
function ConnectionRow<S extends SavedConnection>({
  scope,
  connection,
  clock,
}: {
  scope: ConnectionScope<S>;
  connection: S;
  clock: Clock;
}) {
  const nameId = useId();
  const provider = providerOf(scope.providers, connection.provider);
  const note = givenUpNote(connection, provider);
  return (
    <li aria-labelledby={nameId} className={rowLook}>
      <div className="flex flex-wrap items-baseline gap-x-2">
        <h3 id={nameId} className="font-title text-text">
          {connection.name}
        </h3>
        {connection.name !== provider.label && (
          <p className="text-small text-muted">{provider.label}</p>
        )}
      </div>
      <StatusWords connection={connection} clock={clock} />
      {note !== undefined && <p className="text-muted">{note}</p>}
      <div className="flex flex-wrap items-center gap-2">
        <EditConnectionButton scope={scope} saved={connection} provider={provider} />
        <DeleteConnectionButton
          scope={scope}
          label={scope.label(provider, connection.name)}
          id={connection.id}
        />
      </div>
    </li>
  );
}

/** Every connection, by name. */
export function ConnectionList<S extends SavedConnection>({
  scope,
  connections,
  clock,
}: {
  scope: ConnectionScope<S>;
  connections: readonly S[];
  clock: Clock;
}) {
  return (
    <ul aria-label="Notification connections" className="rounded-card bg-lift-content">
      {connections.map((connection) => (
        <ConnectionRow key={connection.id} scope={scope} connection={connection} clock={clock} />
      ))}
    </ul>
  );
}
