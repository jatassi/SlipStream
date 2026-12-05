import type {
  ReachabilityHopView,
  ReachabilityHopViewWorst,
  ReachabilityRoute,
} from "../api/gen/model";
import { Chip } from "../ui/chip";
import { Data } from "../ui/data";
import { Defined, type Definition, type Term } from "../ui/defined";
import {
  ExposureRoute,
  type ExposureHop,
  type ExposureTerm,
  type ExposureView,
} from "../ui/exposure";
import type { Status } from "../ui/status-mark";
import { RouteMenu } from "./route-menu";
import { hopNames, notTested, results, routeKinds, verdicts } from "./words";

export const routeAnchor = (exposureId: string) => `route-${exposureId}`;

const notes: { readonly [W in ReachabilityHopViewWorst]?: string } = {
  "not-reached": "not reached",
  "not-tested": "not tested",
  "not-used": "not used",
};

/**
 * A hop's mark: red when a failing check points to a relay, amber when it
 * points to a fix, green when it passes. Signal colour comes only from a
 * failing check.
 */
function hopStatus(hop: ReachabilityHopView): Status | undefined {
  if (hop.worst === "passes") {
    return "ok";
  }
  if (hop.worst !== "fails") {
    return undefined;
  }
  const failing = hop.checks.filter((check) => !check.fact && check.result === "fails");
  return failing.some((check) => check.points === "needs-relay") ? "bad" : "warn";
}

/** A hop's label and mark, with its result in words unless its note already says it. */
function hopOf(hop: ReachabilityHopView): ExposureHop {
  const note = notes[hop.worst];
  return {
    label: hopNames[hop.kind],
    result: note === undefined ? results[hop.worst] : undefined,
    status: hopStatus(hop),
    note,
  };
}

const termOf = ({ word, definition }: Term): ExposureTerm => ({ label: word, definition });

function viewOf(route: ReachabilityRoute): ExposureView {
  const { exposure, card } = route;
  const verdict = route.verdict === undefined ? undefined : verdicts[route.verdict];
  const kind =
    route.route === undefined || route.route === "unplaced" ? undefined : routeKinds[route.route];
  const problem = card === "fail" || card === "warn";
  const reached = problem ? "unreachable" : "reachable";
  return {
    id: exposure.id,
    title: exposure.subject,
    kind: kind && termOf(kind),
    hops: route.hops.map((hop) => hopOf(hop)),
    path: `Hops of ${exposure.subject}`,
    state: verdict === undefined ? "unchecked" : reached,
    severity: card === "warn" ? "warn" : "bad",
    verdict: verdict?.word,
    definition: verdict?.definition,
    untested: verdict === undefined || route.tested ? undefined : termOf(notTested),
    folded: route.folded || !route.checked,
  };
}

const isSentence = (words: string | undefined): words is Definition =>
  words?.endsWith(".") ?? false;

/** The families tag, which opens its definition when it has one, as "IPv6 only" does. */
function FamiliesChip({
  families,
  definition,
}: {
  families: string;
  definition: string | undefined;
}) {
  return (
    <Defined term={isSentence(definition) ? { word: families, definition } : { word: families }}>
      {(word) => <Chip look="outline">{word}</Chip>}
    </Defined>
  );
}

/** The route's lines under its hops: the public address and families, then each line about the check. */
function RouteLines({ route }: { route: ReachabilityRoute }) {
  return (
    <div className="flex flex-col gap-1.5 text-muted">
      <span className="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1.5">
        <Data className="min-w-0 truncate">{route.exposure.public}</Data>
        {route.families !== undefined && (
          <FamiliesChip families={route.families} definition={route.familiesDefinition} />
        )}
      </span>
      {!route.checked && <p>Not checked yet.</p>}
      {route.skipped !== null && <p>{route.skipped}</p>}
      {route.testedBy !== undefined && <p className="text-small">{route.testedBy}</p>}
    </div>
  );
}

/**
 * One wanted thing's route on the kit's exposure route: one line once it
 * works and was tested, and otherwise drawn hop by hop, each hop a button
 * that opens it in the Inspector, so the hop where it stops shows.
 */
export function RouteCard({
  route,
  selectedHop,
  onSelectHop,
}: {
  route: ReachabilityRoute;
  selectedHop: number | undefined;
  onSelectHop: (index: number) => void;
}) {
  return (
    <ExposureRoute
      id={routeAnchor(route.exposure.id)}
      // oxlint-disable-next-line jsx-a11y/prefer-tag-over-role -- the kit's row is the route's element, named as a region like the section it replaced
      role="region"
      aria-label={route.exposure.subject}
      className="scroll-mt-20"
      route={viewOf(route)}
      selectedHop={selectedHop}
      onSelectHop={onSelectHop}
      actions={<RouteMenu exposure={route.exposure} ipv6Enough={route.ipv6Enough} />}
      detail={<RouteLines route={route} />}
    />
  );
}
