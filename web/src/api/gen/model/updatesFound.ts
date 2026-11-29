export interface UpdatesFound {
  beta: boolean;
  /** When GitHub published it */
  published: string;
  /** It failed its start-up check here, or a rollback left it. Only Update now installs it */
  skipped: boolean;
  /** Such as 2.5.1 */
  version: string;
}
