import type { ReachabilityActionView, ReachabilityCard } from "../api/gen/model";
import { patchNodeNetworkSettings } from "../api/gen/query/reachability/reachability";
import { useSetUpRelay } from "../relay/setup/use-set-up-relay";
import { useAttempt } from "../targets/attempt";
import { Button } from "../ui/button";
import { Callout } from "../ui/callout";
import { Details } from "../ui/details";
import { FixText } from "./fix";
import { useRefresh } from "./use-refresh";
import { verdicts } from "./words";

export const recommendationAnchor = "recommendation";

const mapPortsKey = "reachability.mapPorts";

function useAction(
  action: ReachabilityActionView | null,
  pair: () => void,
  setUpRelay: () => void,
) {
  const refresh = useRefresh();
  const mapPorts = useAttempt(async () => {
    if (action?.nodeId === undefined) {
      throw new Error("a map-ports action names its Node");
    }
    await patchNodeNetworkSettings(action.nodeId, { values: { [mapPortsKey]: true } });
    await refresh();
  });
  if (action === null) {
    return { button: undefined, failure: null };
  }
  const run = { "map-ports": mapPorts.run, "pair-node": pair, "set-up-relay": setUpRelay }[
    action.kind
  ];
  return {
    button: { label: action.label, onClick: run, busy: mapPorts.busy },
    failure: mapPorts.failure,
  };
}

/** The card's step, then its note when the Origin hop offers IPv6 is enough. */
function Step({ card }: { card: ReachabilityCard }) {
  return (
    <div className="flex flex-col gap-2">
      <FixText fix={card.fix} />
      {card.fix.details !== undefined && (
        <Details>
          <p>{card.fix.details}</p>
        </Details>
      )}
      {card.note !== undefined && <p>{card.note}</p>}
    </div>
  );
}

/**
 * The page's one recommendation. A route that needs a relay is a red card
 * whose button sets up a Relay Node, a route a failing check makes Fixable
 * an amber card with its fix's button, and a route nothing outside the home
 * tested a neutral line offering to add a Node.
 */
export function Recommendation({ card, pair }: { card: ReachabilityCard; pair: () => void }) {
  const relay = useSetUpRelay();
  const action = useAction(card.fix.action, pair, () => {
    relay.start("set-up");
  });
  const word = verdicts[card.verdict].word;
  if (card.kind === "untested") {
    return (
      <div
        id={recommendationAnchor}
        className="flex scroll-mt-20 flex-wrap items-start gap-x-4 gap-y-3 rounded-card bg-lift-content px-4 py-3 text-body"
      >
        <div className="flex min-w-0 flex-[1_1_32ch] flex-col gap-1">
          <p className="font-title text-text">{card.subject}</p>
          <div className="text-muted">
            <Step card={card} />
          </div>
        </div>
        {action.button !== undefined && (
          <Button look="ghost" busy={action.button.busy} onClick={action.button.onClick}>
            {action.button.label}
          </Button>
        )}
        {action.failure}
        {relay.dialog}
      </div>
    );
  }
  return (
    <div id={recommendationAnchor} className="flex scroll-mt-20 flex-col gap-2">
      <Callout
        tone={card.kind === "fail" ? "fail" : "warn"}
        chip={word}
        subject={card.subject}
        {...(action.button && { action: action.button })}
      >
        <Step card={card} />
      </Callout>
      {action.failure}
      {relay.dialog}
    </div>
  );
}
