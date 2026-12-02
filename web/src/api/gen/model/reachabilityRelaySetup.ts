import type { ReachabilityAddressStep } from "./reachabilityAddressStep.ts";
import type { ReachabilityNameCheck } from "./reachabilityNameCheck.ts";
import type { ReachabilityPlexStep } from "./reachabilityPlexStep.ts";
import type { ReachabilityRelayCandidate } from "./reachabilityRelayCandidate.ts";
import type { ReachabilityRelayExposure } from "./reachabilityRelayExposure.ts";
import type { ReachabilityRelayListener } from "./reachabilityRelayListener.ts";
import type { ReachabilityRelaySeat } from "./reachabilityRelaySeat.ts";
import type { ReachabilityRelaySetupLead } from "./reachabilityRelaySetupLead.ts";
import type { ReachabilityStatus } from "./reachabilityStatus.ts";

export interface ReachabilityRelaySetup {
  address: ReachabilityAddressStep;
  /** Paired Nodes with a public IPv4 address */
  candidates: ReachabilityRelayCandidate[];
  /** The certificate name looked up from the Relay Node; null while no name is set */
  dns: ReachabilityNameCheck | null;
  /** The old Relay Node while a move is pending; null without one */
  draining: ReachabilityRelaySeat | null;
  /** Everything set up for use away from home */
  exposures: ReachabilityRelayExposure[];
  /** The Node with the Relaying Role; null while no Node has it */
  holder: ReachabilityRelaySeat | null;
  /** How the server step offers to pair a new server: join-code when the Controller's network is open, node-address otherwise */
  lead: ReachabilityRelaySetupLead;
  /** Each public port of the Relay Node per address family */
  listeners: ReachabilityRelayListener[];
  /** One entry per relayed Plex server */
  plex: ReachabilityPlexStep[];
  /** How often to read this again while the DNS step is open */
  recheckMs: number;
  /** Remote access's status sentence */
  status: ReachabilityStatus;
}
