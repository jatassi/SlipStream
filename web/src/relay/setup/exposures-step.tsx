import { useState } from "react";

import type { ReachabilityRelayExposure } from "../../api/gen/model";
import { useListNodesSuspense } from "../../api/gen/query/nodes/nodes";
import { addExposure, editExposure } from "../../api/gen/query/reachability/reachability";
import { useAttempt } from "../../targets/attempt";
import { Button } from "../../ui/button";
import { Checkbox } from "../../ui/checkbox";
import { SubmitButton } from "../../ui/form";
import { NamedPortForm } from "../named-port-form";
import { useRelayRefresh } from "./refresh";

/**
 * A route ticks to start when it goes through the Relay Node already, or
 * needs a relay and IPv6 is enough is off for it.
 */
const startOf = (exposures: readonly ReachabilityRelayExposure[]) =>
  new Map(
    exposures.map(({ id, relayed, needsRelay, ipv6Enough }) => [
      id,
      relayed || (needsRelay && !ipv6Enough),
    ]),
  );

/** "Add a port": a named port through the Relay Node, saved as it's added. */
function AddPort({ onAdded }: { onAdded: () => Promise<void> }) {
  const [first, ...rest] = useListNodesSuspense().data.nodes;
  const [adding, setAdding] = useState(false);
  if (!adding || first === undefined) {
    return (
      <Button
        onClick={() => {
          setAdding(true);
        }}
      >
        Add a port
      </Button>
    );
  }
  return (
    <NamedPortForm
      nodes={[first, ...rest]}
      save={async (port) => {
        await addExposure({ kind: "named-port", ...port });
        setAdding(false);
        await onAdded();
      }}
      actions={
        <div className="flex gap-2">
          <Button
            onClick={() => {
              setAdding(false);
            }}
          >
            Cancel
          </Button>
          <SubmitButton label="Add port" />
        </div>
      }
    />
  );
}

/**
 * Step 3: one tick per route set up for use away from home. A named port
 * goes only through the Relay Node, so its tick stays on.
 */
export function ExposuresStep({ exposures }: { exposures: readonly ReachabilityRelayExposure[] }) {
  const refresh = useRelayRefresh();
  const [ticked, setTicked] = useState(() => startOf(exposures));
  const changed = exposures.filter(
    ({ id, kind, relayed }) => kind !== "named-port" && (ticked.get(id) ?? relayed) !== relayed,
  );
  const save = useAttempt(async () => {
    await Promise.all(changed.map(({ id, relayed }) => editExposure(id, { relayed: !relayed })));
    await refresh();
  });
  return (
    <div className="flex flex-col items-start gap-3">
      <div className="flex flex-col gap-2">
        {exposures.map(({ id, kind, label, relayed, ipv6Enough }) => (
          <div key={id} className="flex flex-col gap-1">
            <Checkbox
              label={label}
              checked={kind === "named-port" || (ticked.get(id) ?? relayed)}
              disabled={kind === "named-port"}
              onCheckedChange={(checked) => {
                setTicked((now) => new Map(now).set(id, checked));
              }}
            />
            {ipv6Enough && (
              <p className="text-small text-muted">
                IPv6 is enough is on. Ticking it turns IPv6 is enough off.
              </p>
            )}
          </div>
        ))}
      </div>
      <Button busy={save.busy} disabled={changed.length === 0} onClick={save.run}>
        Save
      </Button>
      {save.failure}
      <AddPort onAdded={refresh} />
    </div>
  );
}
