import type { RequestsBrief } from "./requestsBrief.ts";
import type { RequestsFoundAvailability } from "./requestsFoundAvailability.ts";

export interface RequestsFound {
  /** playable when everything released is ready to watch, partly when some of it is, requested when an active Request names some of it */
  availability: RequestsFoundAvailability;
  key: string;
  label: string;
  overview: string;
  /**
   * null when the catalog has none
   * @nullable
   */
  poster: string | null;
  /** The active Request naming it; null for none */
  request: RequestsBrief | null;
  /**
   * null while the Work isn't in the library
   * @nullable
   */
  workId: string | null;
  /**
   * null when the catalog has none
   * @nullable
   */
  year: number | null;
}
