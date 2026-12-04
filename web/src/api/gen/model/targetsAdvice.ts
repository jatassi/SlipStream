import type { TargetsAdviceSuggest } from "./targetsAdviceSuggest.ts";

export interface TargetsAdvice {
  /**
   * The added track that would help; null for none
   * @nullable
   */
  suggest: TargetsAdviceSuggest;
  /**
   * Of those, Works whose only surround tracks are TrueHD or DTS
   * @minimum 0
   */
  surroundOnlyLossless: number;
  /**
   * Plays of its files in the last 30 days that transcoded for audio; null with no Media Server
   * @minimum 0
   * @nullable
   */
  transcodedPlays: number | null;
  /**
   * Works with a file filling the Target
   * @minimum 0
   */
  works: number;
}
