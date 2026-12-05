export type GrabsConversionStage =
  | "queued"
  | "copying"
  | "ready"
  | "running"
  | "paused"
  | "checking"
  | "returning"
  | "landing"
  | "done"
  | "failed"
  | "canceled";
