export interface NodesSettingsPatch {
  /**
   * Seconds; null resets it to its default
   * @nullable
   */
  joinCodeLifetime?: number | null;
  /**
   * Seconds; null resets it to its default
   * @nullable
   */
  offlineGrace?: number | null;
  /**
   * The time zone's name, such as Europe/London; empty uses the Controller's clock and null resets it to its default
   * @maxLength 64
   * @nullable
   */
  timeZone?: string | null;
}
