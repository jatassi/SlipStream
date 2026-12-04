import type { TrashGroupFormat } from "./trashGroupFormat.ts";

export interface TrashFormatGroup {
  /** TRaSH Guides picks the group */
  default: boolean;
  formats: TrashGroupFormat[];
  name: string;
  trashId: string;
}
