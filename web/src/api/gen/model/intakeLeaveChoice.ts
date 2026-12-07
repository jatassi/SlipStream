export interface IntakeLeaveChoice {
  /** @maxLength 64 */
  kind: string;
  /** Leave the row behind; false brings it in */
  leave: boolean;
  /** @maxLength 512 */
  sourceId: string;
}
