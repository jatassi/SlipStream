import type { ApproveInputBodySearch } from "./approveInputBodySearch.ts";
import type { RequestsPickKeys } from "./requestsPickKeys.ts";

export interface ApproveInputBody {
  /** Absent keeps the Request's */
  future?: boolean;
  /** The picks to keep, a subset of the Request's; null or absent keeps every pick */
  picks?: RequestsPickKeys | null;
  /** A new Work only; absent gives the default */
  profileId?: string;
  /**
   * A note to the requester on what approval left out
   * @minLength 1
   * @maxLength 200
   */
  reason?: string;
  /** A new Work only; absent gives the default */
  rootId?: string;
  /** now searches for the approved Items; by-hand searches nothing, for the Admin to search by hand */
  search?: ApproveInputBodySearch;
}
