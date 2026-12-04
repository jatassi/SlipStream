/**
 * older: adjusted by the Target's older choices
 */
export type ConversionsFileAdjustState =
  | "waiting"
  | "adjusting"
  | "failed"
  | "canceled"
  | "not_adjusted"
  | "older";
