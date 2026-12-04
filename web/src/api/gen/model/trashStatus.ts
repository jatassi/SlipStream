import type { TrashTracked } from "./trashTracked.ts";

export interface TrashStatus {
  /**
   * Fields of tracked things the Admin changed
   * @minimum 0
   */
  changedHere: number;
  /**
   * When SlipStream last checked TRaSH Guides; null before a check
   * @nullable
   */
  checkedAt: string | null;
  /** The TRaSH Guides commit the library follows; empty before anything came from TRaSH Guides */
  commit: string;
  /**
   * The commit's date; null before anything came from TRaSH Guides
   * @nullable
   */
  date: string | null;
  /** The enabled Content Types that read TRaSH Guides' data with no Target from TRaSH Guides, in id order */
  missing: string[];
  /**
   * Changes from TRaSH Guides waiting for the Admin
   * @minimum 0
   */
  reviews: number;
  /** How many things of each kind follow TRaSH Guides */
  tracked: TrashTracked;
}
