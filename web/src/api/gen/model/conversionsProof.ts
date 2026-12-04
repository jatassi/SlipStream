import type { ConversionsProofApi } from "./conversionsProofApi.ts";
import type { ConversionsProofClass } from "./conversionsProofClass.ts";
import type { ConversionsProofPath } from "./conversionsProofPath.ts";
import type { ConversionsProofStep } from "./conversionsProofStep.ts";
import type { ConversionsShape } from "./conversionsShape.ts";

export interface ConversionsProof {
  /**
   * null for the processor
   * @nullable
   */
  api: ConversionsProofApi;
  /** any for a step */
  class: ConversionsProofClass;
  /** Such as Intel UHD Graphics 770 */
  device: string;
  /** ffmpeg's last lines, for Details, or mkvmerge_missing for an adjust_dv7 run on a Node without mkvmerge; empty unless it failed */
  error: string;
  /**
   * null unless it failed
   * @nullable
   */
  failedAt: string | null;
  /**
   * When a driver change lost it; null otherwise
   * @nullable
   */
  lostAt: string | null;
  path: ConversionsProofPath;
  /** Whether a pause stops its progress */
  pauses: boolean;
  /**
   * null unless it passed
   * @nullable
   */
  provenAt: string | null;
  /** Zero for a step */
  shape: ConversionsShape;
  /**
   * Its speed at 1080p as a multiple of real time
   * @minimum 0
   */
  speed: number;
  /**
   * What it proves the Node can adjust: adjust for any file, adjust_dv7 for Dolby Vision Profile 7 to Profile 8.1; null for a settings shape
   * @nullable
   */
  step: ConversionsProofStep;
}
