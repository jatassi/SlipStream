import type { QueryClient } from "@tanstack/react-query";

import type {
  IdentityLiveLink,
  MediaserversMyAccess,
  RequestsLibraryPage,
  RequestsMemberStatus,
} from "../api/gen/model";
import { getListMyMediaServerAccessSuspenseQueryOptions } from "../api/gen/query/mediaservers/mediaservers";
import {
  getGetMyRequestsStatusSuspenseQueryOptions,
  getListMemberLibrarySuspenseQueryOptions,
} from "../api/gen/query/requests/requests";
import { ensureQuery } from "../api/query-client";
import { passkeySupport } from "../session/passkey";
import { statusQuery } from "../session/session";
import { platformAuthenticator } from "../session/webauthn";
import type { WelcomeFacts } from "./steps";

/** The facts `/signup` reads from its live link, before the Account exists. */
export const linkFacts = (
  link: IdentityLiveLink,
  passkeys: boolean,
  authenticator: boolean,
): WelcomeFacts => ({
  passkeys,
  platformAuthenticator: authenticator,
  server: link.mediaServers?.[0]?.kind ?? null,
  requests: link.requests === true,
  library: link.library?.some((count) => count.works > 0) === true,
});

/** The same facts `/welcome` reads from the Member's own status, access and library. */
export const memberFacts = (
  status: RequestsMemberStatus,
  access: MediaserversMyAccess,
  library: RequestsLibraryPage,
  passkeys: boolean,
  authenticator: boolean,
): WelcomeFacts => ({
  passkeys,
  platformAuthenticator: authenticator,
  server: access.rows[0]?.server.label ?? null,
  requests: status.open && status.types.length > 0,
  library: library.rows.length > 0,
});

/** Reads what `/welcome` builds its facts from, the device's authenticator included. */
export async function loadMemberFacts(queryClient: QueryClient): Promise<WelcomeFacts> {
  const [status, member, access, library, platform] = await Promise.all([
    queryClient.query({ ...statusQuery, staleTime: "static" }),
    ensureQuery(queryClient, getGetMyRequestsStatusSuspenseQueryOptions()),
    ensureQuery(queryClient, getListMyMediaServerAccessSuspenseQueryOptions()),
    ensureQuery(queryClient, getListMemberLibrarySuspenseQueryOptions({ limit: 1 })),
    platformAuthenticator(),
  ]);
  return memberFacts(member, access, library, passkeySupport(status.passkeys).available, platform);
}
