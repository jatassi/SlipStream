export interface UpdatesFound {
  beta: boolean;
  /** When GitHub published it */
  published: string;
  /** Its start-up check failed here, or an Admin rolled back from it. Only Update now installs it */
  skipped: boolean;
  /** Such as 2.5.1 */
  version: string;
}
