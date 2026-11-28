export interface RequestsProgress {
  /**
   * Bytes downloaded, as last recorded
   * @minimum 0
   */
  done: number;
  /** @minimum 0 */
  total: number;
}
