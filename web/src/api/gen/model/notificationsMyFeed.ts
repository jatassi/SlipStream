import type { NotificationsMyRow } from "./notificationsMyRow.ts";

export interface NotificationsMyFeed {
  /**
   * The cursor for the next page; null at the end
   * @nullable
   */
  before: number | null;
  /** How long History keeps entries, in seconds */
  keptFor: number;
  /** Newest first */
  rows: NotificationsMyRow[];
  /** How many rows are unread, at most 100 */
  unread: number;
}
