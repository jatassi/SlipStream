/**
 * Why the change didn't finish; set at aborted and abandoned
 */
export type HandoverProgressReason =
  | "canceled"
  | "stalled"
  | "backup_failed"
  | "receiver_refused"
  | "receiver_restarted"
  | "staging_failed"
  | "crashed"
  | "abandoned";
