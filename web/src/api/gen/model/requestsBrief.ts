import type { RequestsBriefStage } from "./requestsBriefStage.ts";
import type { RequestsProgress } from "./requestsProgress.ts";

export interface RequestsBrief {
  delayed: boolean;
  following: boolean;
  /** Approved, and the Work is no longer in the library */
  gone: boolean;
  id: string;
  mine: boolean;
  /** Summed over its requested Items' downloads; null while none downloads */
  progress: RequestsProgress | null;
  /**
   * The first day something it requests comes out; null unless unreleased with a known day
   * @nullable
   */
  releaseDay: string | null;
  /**
   * The requester's display name; null for a Former Member
   * @nullable
   */
  requester: string | null;
  stage: RequestsBriefStage;
  /** Nothing it requests is out yet */
  unreleased: boolean;
}
