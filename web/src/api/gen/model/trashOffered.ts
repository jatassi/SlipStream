import type { TrashFormatGroup } from "./trashFormatGroup.ts";
import type { TrashTargetRef } from "./trashTargetRef.ts";
import type { TrashUnrefused } from "./trashUnrefused.ts";

export interface TrashOffered {
  cutoff: string;
  /**
   * The Custom Formats its Target needs under TRaSH Guides' picks
   * @minimum 0
   */
  formats: number;
  /** The Custom Format groups that apply to it */
  groups: TrashFormatGroup[];
  /** TRaSH Guides' qualities SlipStream has no quality for */
  leftOut: string[];
  /** TRaSH Guides' name for it */
  name: string;
  /** The quality profile first-run setup picks for the app */
  recommended: boolean;
  /** The score set its Target reads each Custom Format's score from, such as default or sqp-1-1080p */
  scoreSet: string;
  /** The name its Target takes among the Targets there are */
  targetName: string;
  /** Its Target's qualities, best tier first */
  tiers: (string[] | null)[];
  /** The Target it already is; null when it isn't one */
  tracked: TrashTargetRef | null;
  trashId: string;
  /** Qualities it refuses that read as one its Target accepts, so a tier can't refuse them */
  unrefused: TrashUnrefused[];
  /** The score its Target stops upgrading at, 0 for none */
  upgradeUntil: number;
}
