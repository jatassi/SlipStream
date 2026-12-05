import type { ReachabilityGatewayViewProtocols6Item } from "./reachabilityGatewayViewProtocols6Item.ts";

export interface ReachabilityGatewayView {
  /** The IPv4 router, absent with none */
  address?: string;
  /** The IPv6 router, absent with none */
  address6?: string;
  /** The protocols the IPv6 router answers for opening ports in its firewall */
  protocols6: ReachabilityGatewayViewProtocols6Item[];
  /** The address the router says it has on the internet, empty when it said none */
  wan?: string;
}
