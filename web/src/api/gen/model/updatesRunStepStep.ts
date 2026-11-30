export type UpdatesRunStepStep =
  | "preflight"
  | "download"
  | "finishingJobs"
  | "restart"
  | "startupCheck"
  | "passed";
