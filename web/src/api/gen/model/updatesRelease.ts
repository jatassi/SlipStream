import type { UpdatesNoteBlock } from "./updatesNoteBlock.ts";

export interface UpdatesRelease {
  /** Its release notes, in order */
  notes: UpdatesNoteBlock[];
  published: string;
  version: string;
}
