import { useQuery } from "@tanstack/react-query";
import { useLocation, useNavigate } from "@tanstack/react-router";
import { useEffect, useState } from "react";

import { UnreachableError } from "../../api/errors";
import type { IdentityDeadLink, IdentityLinkView, IdentityLiveLink } from "../../api/gen/model";
import {
  getEmailLinkByToken,
  getGetEmailLinkByTokenQueryKey,
  getGetResetLinkByTokenQueryKey,
  getGetSignupLinkByTokenQueryKey,
  getResetLinkByToken,
  getSignupLinkByToken,
} from "../../api/gen/query/identity/identity";
import { usePref, writePref } from "../../shell/prefs";

export type LinkKind = "signup" | "reset" | "email";

type Kind = {
  readonly noun: string;
  readonly key: (token: string) => readonly unknown[];
  readonly get: (token: string, options: { signal: AbortSignal }) => Promise<IdentityLinkView>;
  /** The tab keeps the token until it's redeemed, so a reload partway keeps the link. */
  readonly kept: boolean;
};

export const kinds: { readonly [K in LinkKind]: Kind } = {
  signup: {
    noun: "link",
    key: getGetSignupLinkByTokenQueryKey,
    get: getSignupLinkByToken,
    kept: true,
  },
  reset: {
    noun: "Reset link",
    key: getGetResetLinkByTokenQueryKey,
    get: getResetLinkByToken,
    kept: false,
  },
  email: {
    noun: "confirmation link",
    key: getGetEmailLinkByTokenQueryKey,
    get: getEmailLinkByToken,
    kept: false,
  },
};

/** Why a link card shows no flow: the Node's reason, or that the Node didn't answer. */
export type Dead = IdentityDeadLink | { readonly reason: "unreached" };

export type LinkState =
  | { readonly state: "loading" }
  | { readonly state: "live"; readonly token: string; readonly link: IdentityLiveLink }
  | { readonly state: "dead"; readonly dead: Dead };

const unknownLink: Dead = { state: "dead", reason: "unknown" };

function tokenIn(hash: string): string | undefined {
  const raw = new URLSearchParams(hash).get("token");
  return raw === null || raw === "" ? undefined : raw;
}

// The token rides in the fragment so it never reaches a log or a Referer.
// The page keeps it and drops it from the address bar, a Signup link's in
// the tab until it's redeemed. Another link opened in the same tab changes
// only the fragment, so the browser doesn't reload and the page takes the
// new token.
function useFragmentToken(kept: boolean): string | undefined {
  const navigate = useNavigate();
  const fromHash = useLocation({ select: (location) => tokenIn(location.hash) });
  const [token, setToken] = useState(fromHash);
  const keptToken = usePref("signupToken");
  if (fromHash !== undefined && fromHash !== token) {
    setToken(fromHash);
  }
  useEffect(() => {
    if (fromHash !== undefined) {
      if (kept) {
        writePref("signupToken", fromHash);
      }
      void navigate({ to: ".", hash: "", search: true, replace: true });
    }
  }, [fromHash, kept, navigate]);
  return fromHash ?? token ?? (kept && keptToken !== "" ? keptToken : undefined);
}

export function useLink(kind: LinkKind): { link: LinkState; recheck: () => void } {
  const { key, get, kept } = kinds[kind];
  const token = useFragmentToken(kept);
  const query = useQuery({
    queryKey: [...key(token ?? "")],
    queryFn: ({ signal }) => get(token ?? "", { signal }),
    enabled: token !== undefined,
  });
  const recheck = () => {
    void query.refetch();
  };
  if (token === undefined) {
    return { link: { state: "dead", dead: unknownLink }, recheck };
  }
  if (query.isPending || query.isRefetching) {
    return { link: { state: "loading" }, recheck };
  }
  if (query.isError) {
    const dead: Dead =
      query.error instanceof UnreachableError ? { reason: "unreached" } : unknownLink;
    return { link: { state: "dead", dead }, recheck };
  }
  const view = query.data;
  return {
    link:
      view.state === "live" ? { state: "live", token, link: view } : { state: "dead", dead: view },
    recheck,
  };
}
