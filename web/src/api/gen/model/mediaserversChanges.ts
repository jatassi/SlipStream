import type { MediaserversChangeView } from "./mediaserversChangeView.ts";

export interface MediaserversChanges {
  /** Newest first */
  changes: MediaserversChangeView[];
  /**
   * The server's unsent changes whose last attempt failed, across every page
   * @minimum 0
   */
  failing: number;
  /** The cursor of the next page; absent on the last */
  next?: string;
  /**
   * The server's unsent changes that aren't failing, across every page
   * @minimum 0
   */
  waiting: number;
}
