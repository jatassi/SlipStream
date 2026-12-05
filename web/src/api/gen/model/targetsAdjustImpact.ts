import type { TargetsAdjustWork } from "./targetsAdjustWork.ts";

export interface TargetsAdjustImpact {
  /** About how much more they take on disk */
  bytes: number;
  /**
   * Works whose dropped audio can't come back
   * @minimum 0
   */
  lost: number;
  /** The Nodes forecast to adjust them */
  nodes: string[];
  /**
   * About how long they all take
   * @minimum 0
   */
  seconds: number;
  /** By title */
  works: TargetsAdjustWork[];
}
