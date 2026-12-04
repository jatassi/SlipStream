export interface TargetsAdjustDrops {
  /**
   * The commentary tracks it drops
   * @minimum 0
   */
  commentary: number;
  /** The ISO 639 codes of the audio languages it drops */
  languages: string[];
}
