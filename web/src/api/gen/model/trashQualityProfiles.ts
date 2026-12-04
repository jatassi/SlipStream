import type { TrashOfferedGroup } from "./trashOfferedGroup.ts";

export interface TrashQualityProfiles {
  /** The TRaSH Guides commit they come from */
  commit: string;
  date: string;
  /** In TRaSH Guides' order */
  groups: TrashOfferedGroup[];
}
