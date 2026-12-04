import type { TrashOffered } from "./trashOffered.ts";

export interface TrashOfferedGroup {
  group: string;
  /** By name */
  qualityProfiles: TrashOffered[];
}
