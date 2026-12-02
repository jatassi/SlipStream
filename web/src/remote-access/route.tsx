import type {
  ReachabilityHopView,
  ReachabilityHopViewWorst,
  ReachabilityRoute,
} from "../api/gen/model";
import { Chip } from "../ui/chip";
import { Data } from "../ui/data";
import type { Term } from "../ui/defined";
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

const hopOf = (hop: ReachabilityHopView): ExposureHop => ({
  label: hopNames[hop.kind],
  name: `${hopNames[hop.kind]}: ${results[hop.worst]}`,
  status: hopStatus(hop),
  note: notes[hop.worst],
});

const termOf = ({ word, definition }: Term): ExposureTerm => ({ label: word, definition });

/** A route the first check hasn't reached yet reads neutral, as one nothing outside tested. */
const notChecked: Term = { word: "Not checked yet" };

function viewOf(route: ReachabilityRoute): ExposureView {
  const { exposure, card } = route;
  const verdict = route.verdict === undefined ? notChecked : verdicts[route.verdict];
  const kind =
    route.route === undefined || route.route === "unplaced" ? undefined : routeKinds[route.route];
  const problem = card === "fail" || card === "warn";
  return {
    id: exposure.id,
    title: exposure.subject,
    kind: kind && termOf(kind),
    hops: route.hops.map((hop) => hopOf(hop)),
    path: `Hops of ${exposure.subject}`,
    state: problem ? "unreachable" : "reachable",
    severity: card === "warn" ? "warn" : "bad",
    verdict: verdict.word,
    definition: verdict.definition,
    untested: route.tested && route.checked ? undefined : termOf(notTested),
    folded: route.folded || !route.checked,
    risk: route.fix?.title ?? route.facts.map(({ text }) => text).join(" "),
  };
}

/** What the kit's route has no place for: the public address and families, then each line about the check. */
function RouteNotes({ route }: { route: ReachabilityRoute }) {
  const facts = route.checked && !route.folded ? route.facts : [];
  return (
    <div className="flex flex-col gap-1.5 px-4 pb-3 text-muted">
      <span className="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1.5">
        <Data className="min-w-0 truncate">{route.exposure.public}</Data>
        {route.families !== undefined && <Chip look="outline">{route.families}</Chip>}
      </span>
      {route.skipped !== null && <p>{route.skipped}</p>}
      {facts.map((fact) => (
        <p key={fact.id}>{fact.text}</p>
      ))}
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
    <section
      id={routeAnchor(route.exposure.id)}
      aria-label={route.exposure.subject}
      className="scroll-mt-20 not-first:shadow-[inset_0_1px_0_var(--line)]"
    >
      <ExposureRoute
        route={viewOf(route)}
        selectedHop={selectedHop}
        onSelectHop={onSelectHop}
        actions={<RouteMenu exposure={route.exposure} />}
      />
      <RouteNotes route={route} />
    </section>
  );
}
