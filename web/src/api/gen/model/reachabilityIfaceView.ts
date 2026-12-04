import type { ReachabilityAddressView } from "./reachabilityAddressView.ts";

export interface ReachabilityIfaceView {
  addresses: ReachabilityAddressView[];
  name: string;
  tunnel: boolean;
}
