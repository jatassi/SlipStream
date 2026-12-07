export type IntakeRefusalCode =
  | "not_v1"
  | "v1_too_old"
  | "v1_too_new"
  | "v1_developer"
  | "wal_without_shm"
  | "unreadable";
