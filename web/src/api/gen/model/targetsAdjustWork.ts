import type { TargetsAdjustDrops } from "./targetsAdjustDrops.ts";
import type { TargetsAdjustWorkAddsItem } from "./targetsAdjustWorkAddsItem.ts";

export interface TargetsAdjustWork {
  adds: TargetsAdjustWorkAddsItem[];
  /** About how much more it takes on disk */
  bytes: number;
  drops: TargetsAdjustDrops;
  /** Its dropped audio can't come back: its download is gone */
  lost: boolean;
  /**
   * About how long it takes
   * @minimum 0
   */
  seconds: number;
  title: string;
  workId: string;
}
