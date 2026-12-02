import { everyPath } from "./refresh";
import type { LiveEffects } from "./types";

const everyRemoteAccess = everyPath(/^\/api\/v1\/remote-access(\/|$)/u);
const everyCertificate = everyPath(/^\/api\/v1\/certificates(\/|$)/u);

/** Remote access, its settings, each Node's Network section and the certificate. */
export const remoteAccessEffects = {
  "reachability.changed": (_data, { refresh }) => {
    refresh(everyRemoteAccess);
  },
  "certificates.changed": (_data, { refresh }) => {
    refresh(everyCertificate);
  },
} satisfies Pick<LiveEffects, "reachability.changed" | "certificates.changed">;
