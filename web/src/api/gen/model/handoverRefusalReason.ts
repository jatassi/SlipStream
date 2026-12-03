export type HandoverRefusalReason =
  | "not_a_worker"
  | "offline"
  | "version"
  | "restoring"
  | "updating"
  | "wiping"
  | "changing"
  | "reconciling"
  | "superseded"
  | "space"
  | "unanswered";
