import type { IdentityGrantedRequests } from "./identityGrantedRequests.ts";
import type { IdentityGrantedServer } from "./identityGrantedServer.ts";

export interface IdentityPendingLink {
  email: string;
  expiresAt: string;
  id: string;
  issuedAt: string;
  /** The Admin who issued it; absent for the API key */
  issuedBy?: string;
  /** The Media Servers the link offers */
  mediaServers: IdentityGrantedServer[];
  /** The Member's request settings the link offers; null when it offers none, and the defaults apply */
  requests: IdentityGrantedRequests | null;
}
