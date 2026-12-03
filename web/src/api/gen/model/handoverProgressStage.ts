export type HandoverProgressStage =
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
