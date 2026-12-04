import type { ReachabilityExposureView } from "./reachabilityExposureView.ts";
import type { ReachabilityFactView } from "./reachabilityFactView.ts";
import type { ReachabilityFixView } from "./reachabilityFixView.ts";
import type { ReachabilityHopView } from "./reachabilityHopView.ts";
import type { ReachabilityIpv6EnoughView } from "./reachabilityIpv6EnoughView.ts";
import type { ReachabilityRouteCard } from "./reachabilityRouteCard.ts";
import type { ReachabilityRouteRoute } from "./reachabilityRouteRoute.ts";
import type { ReachabilityRouteVerdict } from "./reachabilityRouteVerdict.ts";

export interface ReachabilityRoute {
  card: ReachabilityRouteCard;
  /** False until the first check of this route finished */
  checked: boolean;
  exposure: ReachabilityExposureView;
  facts: ReachabilityFactView[];
  /** The families the route offers, as its tag */
  families?: string;
  /** The tag's definition, for IPv6 only */
  familiesDefinition?: string;
  /** The step that fixes the deciding check, null with none */
  fix: ReachabilityFixView | null;
  /** Reachable and tested: the route shows as one line */
  folded: boolean;
  hops: ReachabilityHopView[];
  /** The route menu's IPv6 is enough; absent on a named port and a route through the Admin's own proxy */
  ipv6Enough?: ReachabilityIpv6EnoughView;
  /** @nullable */
  judgedAt: string | null;
  route?: ReachabilityRouteRoute;
  /**
   * Why the route wasn't checked since its last result, null while the Node that serves it is online
   * @nullable
   */
  skipped: string | null;
  /** Every offered family was tested from outside */
  tested: boolean;
  testedBy?: string;
  verdict?: ReachabilityRouteVerdict;
}
