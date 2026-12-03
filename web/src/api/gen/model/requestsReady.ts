import type { RequestsReadyLevel } from "./requestsReadyLevel.ts";

export interface RequestsReady {
  /**
   * Other Items ready to watch
   * @minimum 0
   */
  items: number;
  /** Levels whose released Items are all ready to watch */
  levels: RequestsReadyLevel[];
}
