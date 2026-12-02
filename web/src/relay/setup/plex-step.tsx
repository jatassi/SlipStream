import { useState } from "react";

import type { ReachabilityPlexStep } from "../../api/gen/model";
import { addPlexRelayUrls } from "../../api/gen/query/reachability/reachability";
import { useAttempt } from "../../targets/attempt";
import { Button } from "../../ui/button";
import { ReadOnlyField } from "../../ui/read-only-field";
import { SignalLine } from "../../ui/signal-line";
import { useRelayRefresh } from "./refresh";

const byHand =
  "In Plex, open Settings › Network, choose Show Advanced and add this to Custom server access URLs. Keep the URLs already there.";

function ByHand({ urls }: { urls: readonly string[] }) {
  return (
    <ReadOnlyField label="Custom server access URLs" value={urls.join(",")} description={byHand} />
  );
}

function Server({ plex, relay }: { plex: ReachabilityPlexStep; relay: string }) {
  const refresh = useRelayRefresh();
  const [manual, setManual] = useState<readonly string[]>([]);
  const add = useAttempt(async () => {
    const outcome = await addPlexRelayUrls(plex.exposure);
    setManual(outcome.manual);
    await refresh();
  });
  if (plex.listed) {
    return <SignalLine tone="ok">{`${plex.server} lists ${relay}'s address.`}</SignalLine>;
  }
  if (!plex.writes || manual.length > 0) {
    return <ByHand urls={manual.length > 0 ? manual : plex.urls} />;
  }
  return (
    <div className="flex flex-col items-start gap-2">
      <p className="text-muted">
        {`SlipStream adds ${plex.urls.join(" and ")} to ${plex.server}'s custom server access URLs and keeps the URLs already there.`}
      </p>
      <Button busy={add.busy} onClick={add.run}>
        Add it
      </Button>
      {add.failure}
    </div>
  );
}

/**
 * Step 6: the Relay Node's URLs in each relayed Plex server's custom server
 * access URLs, added by SlipStream, or shown to add by hand while it can't
 * write them.
 */
export function PlexStep({
  plex,
  relay,
}: {
  plex: readonly ReachabilityPlexStep[];
  relay: string | undefined;
}) {
  return (
    <div className="flex flex-col gap-3">
      {plex.map((server) => (
        <Server key={server.exposure} plex={server} relay={relay ?? "the Relay Node"} />
      ))}
    </div>
  );
}
