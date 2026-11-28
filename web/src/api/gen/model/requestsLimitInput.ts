export interface RequestsLimitInput {
  /** @maxLength 64 */
  contentType: string;
  /**
   * Requests a week approved automatically, 0 to 100; null for No limit
   * @nullable
   */
  weekly: number | null;
}
