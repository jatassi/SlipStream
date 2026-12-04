import type { RequestsBrief } from "./requestsBrief.ts";
import type { RequestsReady } from "./requestsReady.ts";
import type { RequestsStandingAvailability } from "./requestsStandingAvailability.ts";

export interface RequestsStanding {
  /** playable when everything released is ready to watch, partly when some of it is, requested when an active Request names some of it */
  availability: RequestsStandingAvailability;
  ready: RequestsReady;
  /**
   * null unless unreleased with a known day
   * @nullable
   */
  releaseDay: string | null;
  /** The active Request naming it, else your own latest ended one; null for none */
  request: RequestsBrief | null;
  /** Nothing of it is out yet, by the catalog's date for a Work not in the library */
  unreleased: boolean;
  /**
   * null while the Work isn't in the library
   * @nullable
   */
  workId: string | null;
}
