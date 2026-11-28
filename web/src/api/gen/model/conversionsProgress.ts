export interface ConversionsProgress {
  /**
   * @minimum 0
   * @maximum 100
   */
  percent: number;
  /** @minimum 0 */
  secondsLeft: number;
  /**
   * Its speed as a multiple of real time
   * @minimum 0
   */
  speed: number;
}
