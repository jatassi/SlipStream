import type { ConversionsAdjustFailure } from "./conversionsAdjustFailure.ts";
import type { ConversionsFileAdjustState } from "./conversionsFileAdjustState.ts";

export interface ConversionsFileAdjust {
  /**
   * null for not_adjusted and older
   * @nullable
   */
  conversionId: string | null;
  /** For failed: why; null otherwise */
  failure: ConversionsAdjustFailure | null;
  /**
   * The Node it runs or is forecast to run on; null with none
   * @nullable
   */
  nodeId: string | null;
  /**
   * For adjusting: how far it is; null otherwise
   * @minimum 0
   * @maximum 100
   * @nullable
   */
  percent: number | null;
  /**
   * For waiting: its place in line, from 1; null otherwise
   * @minimum 1
   * @nullable
   */
  place: number | null;
  /**
   * For waiting: when it is forecast to start; null with no forecast
   * @nullable
   */
  start: string | null;
  /** older: adjusted by the Target's older choices */
  state: ConversionsFileAdjustState;
}
