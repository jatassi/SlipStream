export interface NotificationsMyRow {
  at: string;
  event: string;
  /** The message's first line; empty for none */
  line: string;
  /**
   * The portal path the row opens; null when its Work is gone
   * @nullable
   */
  link: string | null;
  seq: number;
  title: string;
  unread: boolean;
}
