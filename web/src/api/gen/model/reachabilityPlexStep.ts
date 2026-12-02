export interface ReachabilityPlexStep {
  exposure: string;
  /** Plex lists every one of them */
  listed: boolean;
  /** The Plex server's name */
  server: string;
  /** The Relay Node's URLs for Plex's custom server access URLs, IPv4 first */
  urls: string[];
  /** SlipStream can add them itself; false shows the value to add by hand */
  writes: boolean;
}
