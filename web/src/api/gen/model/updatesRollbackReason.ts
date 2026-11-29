export type UpdatesRollbackReason =
  | "noPrevious"
  | "backupDeleted"
  | "filesMissing"
  | "docker"
  | "development"
  | "controllerChanged";
