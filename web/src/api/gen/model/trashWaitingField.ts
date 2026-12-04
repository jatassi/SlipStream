export interface TrashWaitingField {
  /** The TRaSH Guides commit its value comes from */
  commit: string;
  /** Changed both here and in TRaSH Guides; false for a change that waits only because it is held */
  conflict: boolean;
  /** The field; empty for a whole thing TRaSH Guides removed */
  field: string;
  /** Why a check refused TRaSH Guides' value, when one did */
  reason?: string;
  /** TRaSH Guides' value; left out when TRaSH Guides removed it */
  theirs?: unknown;
  /** Its value here; left out when it has none */
  yours?: unknown;
}
