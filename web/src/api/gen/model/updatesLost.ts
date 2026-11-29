export interface UpdatesLost {
  /** @minimum 0 */
  grabs: number;
  /** @minimum 0 */
  imports: number;
  /**
   * Settings changes
   * @minimum 0
   */
  settings: number;
}
