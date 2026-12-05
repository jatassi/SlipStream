import type { DownloadclientsAggregate } from "./downloadclientsAggregate.ts";
import type { ShellAlerts } from "./shellAlerts.ts";
import type { ShellBanner } from "./shellBanner.ts";
import type { ShellSubtitleReports } from "./shellSubtitleReports.ts";

export interface ShellCounts {
  /**
   * The Grabs neither imported nor failed, and the Conversions running
   * @minimum 0
   */
  activity: number;
  alerts: ShellAlerts;
  /**
   * The In progress Requests that are Delayed; requests.changed keeps it current
   * @minimum 0
   */
  delayedRequests: number;
  /** Every download at once; torrents.live keeps it current */
  downloads: DownloadclientsAggregate;
  /**
   * The Imports, of any source, with a file waiting for the Admin, ignored ones aside
   * @minimum 0
   */
  pendingImports: number;
  /**
   * The Pending Requests; requests.changed keeps it current
   * @minimum 0
   */
  pendingRequests: number;
  /** What Reconciling after a restore waits on, for the shell's line; null outside it. reconciling.changed keeps it current */
  reconciling: ShellBanner | null;
  /** The open subtitle reports in Needs you; subtitles.reports-changed keeps it current */
  subtitleReports: ShellSubtitleReports;
}
