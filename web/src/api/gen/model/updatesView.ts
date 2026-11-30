import type { UpdatesDetails } from "./updatesDetails.ts";
import type { UpdatesFound } from "./updatesFound.ts";
import type { UpdatesLead } from "./updatesLead.ts";
import type { UpdatesNode } from "./updatesNode.ts";
import type { UpdatesRelease } from "./updatesRelease.ts";
import type { UpdatesRollback } from "./updatesRollback.ts";
import type { UpdatesRun } from "./updatesRun.ts";
import type { UpdatesViewActionsItem } from "./updatesViewActionsItem.ts";

export interface UpdatesView {
  /** What the Admin may do now */
  actions: UpdatesViewActionsItem[];
  /** The version an update would install; null when there is none */
  candidate: UpdatesFound | null;
  /**
   * This Node's version, such as 2.5.0; null for a development build
   * @nullable
   */
  current: string | null;
  details: UpdatesDetails;
  /** The state the page leads with and its facts. The web client writes the sentence */
  lead: UpdatesLead;
  /** This Node first, then every other */
  nodes: UpdatesNode[];
  /** Whether Roll back is offered, and why not */
  rollback: UpdatesRollback;
  /** The update or rollback running now; null while none runs */
  run: UpdatesRun | null;
  /** Every version after this one up to the candidate, newest first; with no candidate, the versions an update in the last day installed */
  whatsNew: UpdatesRelease[];
}
