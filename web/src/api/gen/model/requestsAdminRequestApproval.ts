/**
 * How it was approved: by an Admin or the API key, automatically within the Member's limit, an Admin's own, or because the library already monitored everything; null unless approved
 * @nullable
 */
export type RequestsAdminRequestApproval = "admin" | "auto" | "own" | "library" | null;
