export interface TargetsMadeRow {
  addedAt: string;
  /** @minimum 0 */
  bytes: number;
  /** @minimum 0 */
  files: number;
  /** Whether an approved Request names the Work, for the Requested by Members filter */
  requested: boolean;
  /** @minimum 0 */
  seconds: number;
  title: string;
  workId: string;
}
