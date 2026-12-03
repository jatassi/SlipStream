import type { RequestsReadyLevel } from "./requestsReadyLevel.ts";

export interface RequestsReady {
  /**
   * Other Items ready to watch
   * @minimum 0
   */
  items: number;
  /** Levels whose released Items are all ready to watch */
  levels: RequestsReadyLevel[];
  /**
   * Items that are out and ready to watch
   * @minimum 0
   */
  playable: number;
  /**
   * Items that are out
   * @minimum 0
   */
  released: number;
}
