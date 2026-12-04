/**
 * The fault
 */
export type ConversionsFailureCode =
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
  | "dv_lost"
  | "dv_unconvertible"
  | "seed_gone";
