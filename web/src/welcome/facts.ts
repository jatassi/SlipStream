import type { QueryClient } from "@tanstack/react-query";

import type {
  IdentityLiveLink,
  MediaserversMyAccess,
  NotificationsMine,
  RequestsLibraryPage,
  RequestsMemberStatus,
} from "../api/gen/model";
import { getListMyMediaServerAccessSuspenseQueryOptions } from "../api/gen/query/mediaservers/mediaservers";
import { getListMyConnectionsSuspenseQueryOptions } from "../api/gen/query/notifications/notifications";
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
  mail: link.mail,
});

/** The same facts `/welcome` reads from the Member's own status, access, library and Email. */
export const memberFacts = (
  status: RequestsMemberStatus,
  access: MediaserversMyAccess,
  library: RequestsLibraryPage,
  mine: NotificationsMine,
  passkeys: boolean,
  authenticator: boolean,
): WelcomeFacts => ({
  passkeys,
  platformAuthenticator: authenticator,
  server: access.rows[0]?.server.label ?? null,
  requests: status.open && status.types.length > 0,
  library: library.rows.length > 0,
  mail: mine.mailSetUp,
});

/** Reads what `/welcome` builds its facts from, the device's authenticator included. */
export async function loadMemberFacts(queryClient: QueryClient): Promise<WelcomeFacts> {
  const [status, member, access, library, mine, platform] = await Promise.all([
    queryClient.query({ ...statusQuery, staleTime: "static" }),
    ensureQuery(queryClient, getGetMyRequestsStatusSuspenseQueryOptions()),
    ensureQuery(queryClient, getListMyMediaServerAccessSuspenseQueryOptions()),
    ensureQuery(queryClient, getListMemberLibrarySuspenseQueryOptions({ limit: 1 })),
    ensureQuery(queryClient, getListMyConnectionsSuspenseQueryOptions()),
    platformAuthenticator(),
  ]);
  return memberFacts(
    member,
    access,
    library,
    mine,
    passkeySupport(status.passkeys).available,
    platform,
  );
}
