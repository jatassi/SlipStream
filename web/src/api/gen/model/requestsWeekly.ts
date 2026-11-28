export interface RequestsWeekly {
  /**
   * null for No limit
   * @minimum 0
   * @maximum 100
   * @nullable
   */
  weekly: number | null;
}
