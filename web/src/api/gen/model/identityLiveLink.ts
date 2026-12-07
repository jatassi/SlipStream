import type { IdentityLibraryCount } from "./identityLibraryCount.ts";
import type { IdentityLiveLinkState } from "./identityLiveLinkState.ts";
import type { IdentityOfferedServer } from "./identityOfferedServer.ts";

export interface IdentityLiveLink {
  /** Who issued the link; absent when the API key or the host command did */
  adminName?: string;
  /** Where the link went: the Account's email, or the new one it confirms */
  email: string;
  expiresAt: string;
  /** Signup links only: Works ready to watch by Content Type */
  library?: IdentityLibraryCount[];
  /** Mail is set up, so Joining offers the email row */
  mail: boolean;
  /** Signup links only: the Media Servers the link offers that are still shown to Members. Absent on Reset and email links */
  mediaServers?: IdentityOfferedServer[];
  /** Signup links only: up to 16 poster image paths, newest first */
  posters?: string[];
  /** Signup links only: whether Members can request anything now */
  requests?: boolean;
  serverName: string;
  /** Reset links only: the Account has no PIN yet, so the page reads Set your PIN */
  setPin?: boolean;
  state: IdentityLiveLinkState;
}
