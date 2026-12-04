import type { TrashMarkApp } from "./trashMarkApp.ts";
import type { TrashMarkKind } from "./trashMarkKind.ts";

export interface TrashMark {
  app: TrashMarkApp;
  /** The fields the Admin changed, such as name, score:<trash_id> or size:webdl-1080p.min */
  changedHere: string[];
  /** For a Target, each set of Custom Formats TRaSH Guides says to score only one of that it scores two or more of, by name */
  conflictSets: (string[] | null)[];
  /** The Content Type whose template it is, for kind naming */
  contentType?: string;
  /** The Custom Format, for kind format */
  formatId?: string;
  id: string;
  kind: TrashMarkKind;
  /** The Custom Format's or Target's name, or the template's field, such as file.standard */
  name: string;
  /** TRaSH Guides no longer has it */
  removed: boolean;
  /** The Target, for kind target */
  targetId?: string;
  /** TRaSH Guides' trash_id, or for a template its naming key, such as file.plex-tmdb */
  trashId: string;
  /**
   * Its changes from TRaSH Guides waiting for the Admin
   * @minimum 0
   */
  waiting: number;
}
