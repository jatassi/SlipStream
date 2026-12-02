import type { ReachabilityRelaySetup } from "../../api/gen/model";
import { SignalLine } from "../../ui/signal-line";

/** The Relay Node, whether it is connected, and each port it couldn't listen on. */
export function Holder({ setup }: { setup: ReachabilityRelaySetup }) {
  const { holder, listeners } = setup;
  if (holder === null) {
    return null;
  }
  return (
    <div className="flex flex-col gap-2">
      {holder.standing === "online" ? (
        <p className="text-muted">{holder.name} has the Relaying Role.</p>
      ) : (
        <SignalLine tone="warn">
          {holder.name} has the Relaying Role and isn&apos;t connected. It starts relaying once
          it&apos;s back.
        </SignalLine>
      )}
      {listeners.flatMap(({ forward, family, problem }) =>
        problem === undefined
          ? []
          : [
              <SignalLine key={`${forward}-${family}`} tone="fail">
                {problem}
              </SignalLine>,
            ],
      )}
    </div>
  );
}
