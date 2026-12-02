import { useState } from "react";

import type { ReachabilityRelayExposure } from "../../api/gen/model";
import { editExposure } from "../../api/gen/query/reachability/reachability";
import { useAttempt } from "../../targets/attempt";
import { Button } from "../../ui/button";
import { Checkbox } from "../../ui/checkbox";
import { useRelayRefresh } from "./refresh";

/** A route ticks to start when it goes through the Relay Node already or needs a relay. */
const startOf = (exposures: readonly ReachabilityRelayExposure[]) =>
  new Map(exposures.map(({ id, relayed, needsRelay }) => [id, relayed || needsRelay]));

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
        {exposures.map(({ id, kind, label, relayed }) => (
          <Checkbox
            key={id}
            label={label}
            checked={kind === "named-port" || (ticked.get(id) ?? relayed)}
            disabled={kind === "named-port"}
            onCheckedChange={(checked) => {
              setTicked((now) => new Map(now).set(id, checked));
            }}
          />
        ))}
      </div>
      <Button busy={save.busy} disabled={changed.length === 0} onClick={save.run}>
        Save
      </Button>
      {save.failure}
    </div>
  );
}
