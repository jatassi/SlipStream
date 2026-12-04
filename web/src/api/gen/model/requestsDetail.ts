import type { RequestsDetailApproval } from "./requestsDetailApproval.ts";
import type { RequestsDetailBlocked } from "./requestsDetailBlocked.ts";
import type { RequestsDetailDelayedWhyItem } from "./requestsDetailDelayedWhyItem.ts";
import type { RequestsDetailStage } from "./requestsDetailStage.ts";
import type { RequestsLevelStage } from "./requestsLevelStage.ts";
import type { RequestsPick } from "./requestsPick.ts";
import type { RequestsPicks } from "./requestsPicks.ts";
import type { RequestsPlacement } from "./requestsPlacement.ts";
import type { RequestsProgress } from "./requestsProgress.ts";
import type { RequestsRequester } from "./requestsRequester.ts";

export interface RequestsDetail {
  /**
   * How it was approved: by an Admin or the API key, automatically within the Member's limit, an Admin's own, or because the library already monitored everything; null unless approved
   * @nullable
   */
  approval: RequestsDetailApproval;
  /**
   * null until it is ready to watch
   * @nullable
   */
  availableAt: string | null;
  /**
   * Why an approval when it was made couldn't add it; null for none
   * @nullable
   */
  blocked: RequestsDetailBlocked;
  contentType: string;
  /**
   * null while Pending
   * @nullable
   */
  decidedAt: string | null;
  /**
   * The Admin who approved or denied it; null for the API key, an automatic approval, a deleted Admin and while Pending
   * @nullable
   */
  decidedBy: string | null;
  /** The Profile and root an approval gives a new Work */
  defaults: RequestsPlacement;
  /** Something released that it requests isn't ready to watch after the Delayed time, failed to download and isn't searched for again, or isn't monitored any more */
  delayed: boolean;
  /** Each reason it is Delayed: no_file after the Delayed time, failed when a download failed and searching stopped, unmonitored when it isn't monitored any more; empty unless Delayed */
  delayedWhy: RequestsDetailDelayedWhyItem[];
  /** Items a refresh adds are part of the Request */
  future: boolean;
  /** Approved, and the Work is no longer in the library */
  gone: boolean;
  /** Picks the Work no longer has */
  gonePicks: RequestsPick[];
  id: string;
  inLibrary: boolean;
  /** The Work's catalog key */
  key: string;
  /** The Work's title when the Request was made */
  label: string;
  /** Each top level a pick touches, in the Work's order */
  levels: RequestsLevelStage[];
  madeAt: string;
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
  /** null for a Former Member */
  requester: RequestsRequester | null;
  /**
   * How many Items approving searches for
   * @minimum 0
   */
  searchItems: number;
  stage: RequestsDetailStage;
  /** Nothing it requests is out yet */
  unreleased: boolean;
  /**
   * How many Accounts follow it
   * @minimum 0
   */
  watchers: number;
  /** The Work's own Profile and root; null while it isn't in the library */
  work: RequestsPlacement | null;
  /**
   * null while the Work isn't in the library
   * @nullable
   */
  workId: string | null;
}
