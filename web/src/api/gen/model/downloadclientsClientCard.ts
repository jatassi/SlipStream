import type { DownloadclientsClientFacts } from "./downloadclientsClientFacts.ts";
import type { DownloadclientsDiskGuard } from "./downloadclientsDiskGuard.ts";
import type { DownloadclientsDownloadsVolume } from "./downloadclientsDownloadsVolume.ts";
import type { DownloadclientsExternalClient } from "./downloadclientsExternalClient.ts";
import type { DownloadclientsLimits } from "./downloadclientsLimits.ts";
import type { DownloadclientsRoutedTracker } from "./downloadclientsRoutedTracker.ts";
import type { DownloadclientsTotals } from "./downloadclientsTotals.ts";

export interface DownloadclientsClientCard {
  /** The built-in client as it reports itself, absent until it does and while inStep is false */
  client?: DownloadclientsClientFacts;
  /** Set while the disk guard holds the Node's new downloads: its downloads volume is below its error level */
  diskGuard?: DownloadclientsDiskGuard;
  /** The downloads folder's volume as last sampled, absent until the first sample */
  downloads?: DownloadclientsDownloadsVolume;
  /** The Node no longer holds Downloading and takes no new Grabs while its Torrents finish */
  draining: boolean;
  /** The Node's external clients, by name */
  externals: DownloadclientsExternalClient[];
  /**
   * The external client the Node's new Grabs go to; null for its built-in client
   * @nullable
   */
  grabsTo: string | null;
  /** The Node is connected and on the Controller's version; while it isn't, the card has no client */
  inStep: boolean;
  limits: DownloadclientsLimits;
  nodeId: string;
  nodeName: string;
  /**
   * The built-in client's live Torrents
   * @minimum 0
   */
  torrents: number;
  /** Added up over the built-in client's live Torrents */
  totals: DownloadclientsTotals;
  /** The private Trackers whose Grabs download on the built-in client now, by name */
  trackers: DownloadclientsRoutedTracker[];
}
