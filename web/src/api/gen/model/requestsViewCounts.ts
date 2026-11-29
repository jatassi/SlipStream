export interface RequestsViewCounts {
  /** @minimum 0 */
  available: number;
  /**
   * The In progress Requests that are Delayed
   * @minimum 0
   */
  delayed: number;
  /** @minimum 0 */
  denied: number;
  /** @minimum 0 */
  inProgress: number;
  /** @minimum 0 */
  pending: number;
}
