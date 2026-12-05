import type { ReachabilityCardKind } from "./reachabilityCardKind.ts";
import type { ReachabilityCardVerdict } from "./reachabilityCardVerdict.ts";
import type { ReachabilityFixView } from "./reachabilityFixView.ts";

export interface ReachabilityCard {
  exposureId: string;
  fix: ReachabilityFixView;
  kind: ReachabilityCardKind;
  /** A line under the step while the Origin hop offers IPv6 is enough */
  note?: string;
  subject: string;
  verdict: ReachabilityCardVerdict;
}
