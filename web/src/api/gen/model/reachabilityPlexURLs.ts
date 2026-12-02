export interface ReachabilityPlexURLs {
  /** What to add in Plex by hand while SlipStream can't write it; empty once it wrote */
  manual: string[];
  /** SlipStream added the URLs to Plex */
  wrote: boolean;
}
