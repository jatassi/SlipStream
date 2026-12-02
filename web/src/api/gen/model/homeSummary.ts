import type { HomeJobs } from "./homeJobs.ts";
import type { HomeNeedsYou } from "./homeNeedsYou.ts";
import type { HomeRecent } from "./homeRecent.ts";
import type { HomeRelayOutage } from "./homeRelayOutage.ts";

export interface HomeSummary {
  jobs: HomeJobs;
  needsYou: HomeNeedsYou;
  recent: HomeRecent;
  /** The Relay Node while it has been offline past the Offline grace; null while it is online or no Node has the Relaying Role */
  relay: HomeRelayOutage | null;
}
