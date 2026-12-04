import { useState } from "react";

import type { ReachabilityRemoteAccess } from "../api/gen/model";
import { useSetUpRelay } from "../relay/setup/use-set-up-relay";
import { Tray, flushInTray } from "../ui/tray";
import { HopInspector, type SelectedHop } from "./hop-inspector";
import { Recommendation } from "./recommendation";
import { RouteCard } from "./route";
import { StatusHead, routesAnchor } from "./status";

type Selection = { readonly exposureId: string; readonly hop: number };

function selectedOf(
  page: ReachabilityRemoteAccess,
  selection: Selection | undefined,
): SelectedHop | undefined {
  const route = page.routes.find((candidate) => candidate.exposure.id === selection?.exposureId);
  const hop = selection === undefined ? undefined : route?.hops[selection.hop];
  return route === undefined || hop === undefined || !route.checked || route.folded
    ? undefined
    : { exposure: route.exposure, ipv6Enough: route.ipv6Enough, hop, judgedAt: route.judgedAt };
}

/** The head of the page once something is set up: the sentence, the card and the routes. */
export function Wanted({ page, pair }: { page: ReachabilityRemoteAccess; pair: () => void }) {
  const [selection, setSelection] = useState<Selection>();
  const relay = useSetUpRelay();
  const selected = selectedOf(page, selection);
  if (selection !== undefined && selected === undefined) {
    setSelection(undefined);
  }
  return (
    <>
      <StatusHead page={page} />
      {page.card !== null && (
        <div className="mb-6">
          <Recommendation
            card={page.card}
            pair={pair}
            setUpRelay={() => {
              relay.start("set-up");
            }}
          />
        </div>
      )}
      {relay.dialog}
      <Tray id={routesAnchor} title="Routes">
        <div className={flushInTray}>
          {page.routes.map((route) => (
            <RouteCard
              key={route.exposure.id}
              route={route}
              selectedHop={selection?.exposureId === route.exposure.id ? selection.hop : undefined}
              onSelectHop={(hop) => {
                setSelection({ exposureId: route.exposure.id, hop });
              }}
            />
          ))}
        </div>
      </Tray>
      <HopInspector
        selected={selected}
        onClose={() => {
          setSelection(undefined);
        }}
      />
    </>
  );
}
