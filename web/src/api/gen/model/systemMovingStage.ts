/**
 * Absent on a Serving Worker
 */
export type SystemMovingStage =
  | "pausing"
  | "freezing"
  | "shipping"
  | "committed"
  | "stepping-down"
  | "aborted"
  | "abandoned"
  | "receiving"
  | "staged"
  | "swapping"
  | "swapped"
  | "going"
  | "swapping-back";
