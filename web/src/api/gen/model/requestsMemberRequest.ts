import type { RequestsLevelStage } from "./requestsLevelStage.ts";
import type { RequestsMemberRequestApproval } from "./requestsMemberRequestApproval.ts";
import type { RequestsMemberRequestStage } from "./requestsMemberRequestStage.ts";
import type { RequestsPicks } from "./requestsPicks.ts";
import type { RequestsProgress } from "./requestsProgress.ts";

export interface RequestsMemberRequest {
  /**
   * On your own approved Request, how it was approved: by an Admin, automatically within your limit, as an Admin's own, or because the library already monitored everything; null otherwise
   * @nullable
   */
  approval: RequestsMemberRequestApproval;
  /**
   * null until it is ready to watch
   * @nullable
   */
  availableAt: string | null;
  contentType: string;
  /**
   * null while Pending
   * @nullable
   */
  decidedAt: string | null;
  /** Something released that it requests isn't ready to watch after the Delayed time, failed to download and isn't searched for again, or isn't monitored any more */
  delayed: boolean;
  /**
   * On a denied Request you made or follow, the display name of the Admin who denied it; null otherwise, and for the API key or a deleted Admin
   * @nullable
   */
  deniedBy: string | null;
  /** On your own Request, the display name of who it passes to if you cancel */
  followedBy?: string;
  /** The caller follows it */
  following: boolean;
  /** Items a refresh adds are part of the Request */
  future: boolean;
  /** Approved, and the Work is no longer in the library */
  gone: boolean;
  id: string;
  /** The Work's catalog key */
  key: string;
  /** The Work's title when the Request was made */
  label: string;
  /** Each top level a pick touches, in the Work's order */
  levels: RequestsLevelStage[];
  madeAt: string;
  /** The caller made it */
  mine: boolean;
  /** The requester's note, only to the requester, the Accounts that follow it and Admins */
  note?: string;
  picks: RequestsPicks;
  /**
   * The poster's image path; null when the catalog had none
   * @nullable
   */
  poster: string | null;
  /** Summed over its requested Items' downloads, at any stage; null while none downloads */
  progress: RequestsProgress | null;
  /** Why it was denied, or what approval left out, only to the requester, the Accounts that follow it and Admins */
  reason?: string;
  /**
   * The next day something it requests comes out; null for none
   * @nullable
   */
  releaseDay: string | null;
  /**
   * The requester's display name; null for a Former Member
   * @nullable
   */
  requester: string | null;
  stage: RequestsMemberRequestStage;
  /** Nothing it requests is out yet */
  unreleased: boolean;
  /**
   * How many Accounts follow it
   * @minimum 0
   */
  watchers: number;
  /**
   * null while the Work isn't in the library
   * @nullable
   */
  workId: string | null;
}
