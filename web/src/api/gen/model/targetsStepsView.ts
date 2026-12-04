import type { TargetsAdvice } from "./targetsAdvice.ts";

export interface TargetsStepsView {
  /**
   * Files SlipStream adjusted
   * @minimum 0
   */
  adjustedFiles: number;
  advice: TargetsAdvice;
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
