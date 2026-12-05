export interface ShellSubtitleReports {
  /** @minimum 0 */
  waiting: number;
  /**
   * The Work when exactly one report waits; null otherwise
   * @nullable
   */
  work: string | null;
}
