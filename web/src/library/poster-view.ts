import type { FilesState, FilesStateCounts } from "../api/gen/model";
import { posterArt } from "../ui/artwork";
import { stateOrder } from "../ui/state-marks";
import type { PosterView } from "../ui/work";
import type { LibraryWork } from "./rows";

const tones: { readonly [S in FilesState]: PosterView["tone"] } = {
  failed: "failed",
  missing: "missing",
  downloading: "downloading",
  converting: "converting",
  upgradable: "complete",
  unreleased: "missing",
  met: "complete",
};

/** The share of its counts met, 0 with none. */
function metShare(counts: FilesStateCounts): number {
  const all = stateOrder.reduce((sum, state) => sum + (counts[state] ?? 0), 0);
  return all === 0 ? 0 : (counts.met ?? 0) / all;
}

/**
 * The poster's mark: a ring filled to the share met, of its Items for a Work
 * of many, a red dot once it has failed, and none while it's complete. The
 * words under the poster say the status, so the mark says no words.
 */
export const posterView = (work: LibraryWork): PosterView => ({
  id: work.id,
  title: work.label,
  year: work.availableOn === undefined ? null : Number(work.availableOn.slice(0, 4)),
  art: posterArt(work.poster),
  tone: work.status === undefined ? "complete" : tones[work.status],
  met: metShare(work.type.items === "many" ? work.itemStatus : work.cells),
  progress: null,
  line: null,
  label: work.label,
});
