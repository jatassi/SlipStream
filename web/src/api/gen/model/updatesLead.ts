import type { UpdatesCheckFailingLead } from "./updatesCheckFailingLead.ts";
import type { UpdatesDevelopmentLead } from "./updatesDevelopmentLead.ts";
import type { UpdatesDockerControllerLead } from "./updatesDockerControllerLead.ts";
import type { UpdatesDueTonightLead } from "./updatesDueTonightLead.ts";
import type { UpdatesHeldByConversionLead } from "./updatesHeldByConversionLead.ts";
import type { UpdatesHeldByReconcilingLead } from "./updatesHeldByReconcilingLead.ts";
import type { UpdatesHeldByWaitLead } from "./updatesHeldByWaitLead.ts";
import type { UpdatesNeedsAdminLead } from "./updatesNeedsAdminLead.ts";
import type { UpdatesOnlyTellMeLead } from "./updatesOnlyTellMeLead.ts";
import type { UpdatesRolledBackAutoLead } from "./updatesRolledBackAutoLead.ts";
import type { UpdatesRollingBackLead } from "./updatesRollingBackLead.ts";
import type { UpdatesSkippedLead } from "./updatesSkippedLead.ts";
import type { UpdatesSpaceShortLead } from "./updatesSpaceShortLead.ts";
import type { UpdatesUpdatedTodayLead } from "./updatesUpdatedTodayLead.ts";
import type { UpdatesUpdatingLead } from "./updatesUpdatingLead.ts";
import type { UpdatesUpToDateLead } from "./updatesUpToDateLead.ts";

export type UpdatesLead =
  | UpdatesDevelopmentLead
  | UpdatesUpdatingLead
  | UpdatesRollingBackLead
  | UpdatesRolledBackAutoLead
  | UpdatesNeedsAdminLead
  | UpdatesDockerControllerLead
  | UpdatesSpaceShortLead
  | UpdatesHeldByReconcilingLead
  | UpdatesHeldByConversionLead
  | UpdatesHeldByWaitLead
  | UpdatesDueTonightLead
  | UpdatesSkippedLead
  | UpdatesOnlyTellMeLead
  | UpdatesUpdatedTodayLead
  | UpdatesCheckFailingLead
  | UpdatesUpToDateLead;
