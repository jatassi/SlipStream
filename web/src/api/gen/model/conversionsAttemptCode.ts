/**
 * The fault; absent when none
 */
export type ConversionsAttemptCode =
  | "encoder"
  | "filter"
  | "device"
  | "crash"
  | "stalled"
  | "short_output"
  | "streams"
  | "copy_failed"
  | "return_failed"
  | "unreadable"
  | "container_audio"
  | "refused"
  | "disk_full"
  | "dv_lost"
  | "dv_unconvertible"
  | "seed_gone";
