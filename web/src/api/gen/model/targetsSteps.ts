import type { TargetsStepsContainer } from "./targetsStepsContainer.ts";

export interface TargetsSteps {
  /**
   * @minimum 192
   * @maximum 640
   */
  ac3Kbps: number;
  /** Add a 5.1 Dolby Digital track when the main track is surround and its language has no Dolby Digital surround track */
  addAc3: boolean;
  /** Add a stereo track at an even loudness */
  addStereo: boolean;
  /** keep leaves the container as downloaded, except one that can't hold the added tracks */
  container: TargetsStepsContainer;
  /** Convert Dolby Vision Profile 7 to Profile 8.1 */
  dolbyVision7To81: boolean;
  dropCommentary: boolean;
  /** Drop audio in languages the Target's Audio language filter refuses */
  dropLanguages: boolean;
  /**
   * The stereo track's loudness target, in LUFS
   * @minimum -70
   * @maximum -5
   */
  loudnessLufs: number;
  /**
   * The stereo track's loudness range, in LU
   * @minimum 1
   * @maximum 50
   */
  loudnessRange: number;
  /**
   * The one Node its files are adjusted on; null for any Node that can
   * @nullable
   */
  runOnNodeId: string | null;
  /**
   * @minimum 96
   * @maximum 320
   */
  stereoKbps: number;
  /**
   * The stereo track's true peak limit, in dBTP
   * @minimum -9
   * @maximum 0
   */
  truePeakDb: number;
}
