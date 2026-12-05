import type { TargetsAdvice } from "./targetsAdvice.ts";
import type { TargetsMkvmergeMissing } from "./targetsMkvmergeMissing.ts";

export interface TargetsStepsView {
  /**
   * Files SlipStream adjusted
   * @minimum 0
   */
  adjustedFiles: number;
  advice: TargetsAdvice;
  /** An online Node with the Converting Role has proved converting Dolby Vision Profile 7 to Profile 8.1 */
  dolbyVision7Proved: boolean;
  /** Online Nodes with the Converting Role whose Dolby Vision Profile 7 test run found no MKVToolNix */
  mkvmergeMissing: TargetsMkvmergeMissing[];
  /** No online Node has the Converting Role */
  noNode: boolean;
  /**
   * Works whose files the choices would change and that aren't adjusted
   * @minimum 0
   */
  notAdjusted: number;
  /**
   * Files adjusted by older choices
   * @minimum 0
   */
  olderFiles: number;
  /**
   * Works whose files stay MKV when MP4 is chosen
   * @minimum 0
   */
  staysMkv: number;
}
