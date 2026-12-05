import type { SettingField } from "./settingField.ts";
import type { TrashTracked } from "./trashTracked.ts";
import type { TrashTypeApp } from "./trashTypeApp.ts";

export interface TrashStatus {
  /** The app whose TRaSH Guides data each enabled Content Type reads, in id order */
  apps: TrashTypeApp[];
  /** The library follows a snapshot this server doesn't hold, as after a restore onto a new machine; nothing is compared until a download reads it */
  behind: boolean;
  /**
   * Fields of tracked things the Admin changed
   * @minimum 0
   */
  changedHere: number;
  /**
   * When the last download from GitHub succeeded; null before one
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
  /**
   * Why the latest download from GitHub failed, in words; null when it worked
   * @nullable
   */
  failure: string | null;
  /** The enabled Content Types that read TRaSH Guides' data with no Target from TRaSH Guides, in id order */
  missing: string[];
  /**
   * Custom Formats the Targets' picked groups newly offer that TRaSH Guides doesn't tick, which each Target's tracking lists
   * @minimum 0
   */
  newChoices: number;
  /**
   * Changes from TRaSH Guides waiting for the Admin
   * @minimum 0
   */
  reviews: number;
  /** Changes from TRaSH Guides, then how often the check runs */
  settings: SettingField[];
  /** How many things of each kind follow TRaSH Guides */
  tracked: TrashTracked;
}
