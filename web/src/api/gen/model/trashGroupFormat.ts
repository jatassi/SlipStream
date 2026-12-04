export interface TrashGroupFormat {
  /** TRaSH Guides picks it */
  default: boolean;
  name: string;
  /** Comes with the group; any other is picked one at a time */
  required: boolean;
  trashId: string;
}
