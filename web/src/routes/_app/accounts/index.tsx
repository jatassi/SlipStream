import { createFileRoute } from "@tanstack/react-router";
import { useState } from "react";
import { z } from "zod";

import { AccountTable } from "../../../accounts/account-table";
import { NeedsYou } from "../../../accounts/needs-you";
import { PendingLinks } from "../../../accounts/pending-links";
import { NewSignupLinkButton, NewSignupLinkDialog } from "../../../accounts/signup-link-dialog";
import {
  getListAccountsSuspenseQueryOptions,
  getListSignupLinksSuspenseQueryOptions,
  useListAccountsSuspense,
  useListSignupLinksSuspense,
} from "../../../api/gen/query/identity/identity";
import { getListMediaServerAccessSuspenseQueryOptions } from "../../../api/gen/query/mediaservers/mediaservers";
import { getListRequestUsageSuspenseQueryOptions } from "../../../api/gen/query/requests/requests";
// oxlint-disable-next-line import/max-dependencies -- Accounts loads its table, pending links, access and this week's Requests before it draws
import { getListContentTypesSuspenseQueryOptions } from "../../../api/gen/query/works/works";
import { ensureQuery } from "../../../api/query-client";
import { resetLinkReach } from "../../../live/reset-links";
import { Page, PagePending } from "../../../shell/page";
import { Button } from "../../../ui/button";
import { ResetLinksDialog } from "./-reset-links-dialog";

export const Route = createFileRoute("/_app/accounts/")({
  staticData: { title: "Accounts" },
  validateSearch: z.object({ newLink: z.literal(true).optional().catch(undefined) }),
  loader: ({ context }) =>
    Promise.all([
      ensureQuery(context.queryClient, getListAccountsSuspenseQueryOptions()),
      ensureQuery(context.queryClient, getListSignupLinksSuspenseQueryOptions()),
      ensureQuery(context.queryClient, getListMediaServerAccessSuspenseQueryOptions()),
      ensureQuery(context.queryClient, getListRequestUsageSuspenseQueryOptions()),
      ensureQuery(context.queryClient, getListContentTypesSuspenseQueryOptions()),
    ]),
  pendingComponent: () => <PagePending label="Loading Accounts" shape="table" lines={1} />,
  component: AccountsPage,
});

function AccountsPage() {
  const { accounts } = useListAccountsSuspense().data;
  const { links } = useListSignupLinksSuspense().data;
  const { newLink } = Route.useSearch();
  const navigate = Route.useNavigate();
  const [sending, setSending] = useState(false);
  const setLinkOpen = (open: boolean) => {
    void navigate({ search: open ? { newLink: true } : {}, replace: !open });
  };
  return (
    <Page
      action={
        <div className="flex gap-2">
          {resetLinkReach(accounts).due.length > 0 && (
            <Button
              onClick={() => {
                setSending(true);
              }}
            >
              Send Reset links
            </Button>
          )}
          <NewSignupLinkButton
            onClick={() => {
              setLinkOpen(true);
            }}
          />
        </div>
      }
    >
      <div className="flex flex-col gap-6">
        <NeedsYou />
        <AccountTable accounts={accounts} />
        <PendingLinks links={links} />
      </div>
      <NewSignupLinkDialog open={newLink === true} onOpenChange={setLinkOpen} />
      <ResetLinksDialog accounts={accounts} open={sending} onOpenChange={setSending} />
    </Page>
  );
}
