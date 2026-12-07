import { type QueryClient, skipToken, useQuery } from "@tanstack/react-query";

import type { IdentityAccountRow } from "../api/gen/model";
import type { PayloadOf } from "./types";

/** Whether each Account's email of one batch went out, by Account id, as identity.reset-link-sent says. */
export type Settled = Readonly<Record<string, boolean>>;

const settledKey = (batch: string) => ["reset-links-sent", batch] as const;

export function takeResetLinkSent(
  queryClient: QueryClient,
  { batch, account, sent }: PayloadOf<"identity.reset-link-sent">,
) {
  queryClient.setQueryData<Settled>(settledKey(batch), (settled) => ({
    ...settled,
    [account]: sent,
  }));
}

export function useSettled(batch: string): Settled {
  return useQuery<Settled>({ queryKey: settledKey(batch), queryFn: skipToken }).data ?? {};
}

const neverSignedIn = (account: IdentityAccountRow) =>
  account.lastSignInAt === undefined && !account.disabled;

/** Who a batch from Accounts reaches, and who it can't for want of an email. */
export function resetLinkReach(accounts: readonly IdentityAccountRow[]) {
  const waiting = accounts.filter((account) => neverSignedIn(account));
  return {
    due: waiting.filter((account) => account.email !== undefined),
    noEmail: waiting.filter((account) => account.email === undefined),
  };
}
