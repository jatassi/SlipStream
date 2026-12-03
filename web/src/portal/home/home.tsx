import { type QueryClient, useSuspenseQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";

import type { MediaserversMyAccessRow } from "../../api/gen/model";
import { getListContentTypesSuspenseQueryOptions } from "../../api/gen/query/works/works";
import { ensureQuery } from "../../api/query-client";
import { loadMyAccess, myAccess } from "../../media-servers/access/portal";
import { useAccount } from "../../session/session";
import { Page } from "../../shell/page";
import { Button } from "../../ui/button";
import { Empty } from "../../ui/empty";
// oxlint-disable-next-line import/max-dependencies -- Home lays out the lead, Finish setting up, the Requests tray, Recently added and the hint
import { Tray } from "../../ui/tray";
import { memberStatus, useMemberContext } from "../context";
import { usePortalMine } from "../mine";
import { MemberRequestRow } from "../request-row";
import { searchToRequest } from "../search/library-grid";
import { FinishSettingUp } from "./finish-setting-up";
import { SearchHint } from "./hint";
import { HomeLead } from "./home-lead";
import { homeLead } from "./lead";
import { useLastVisit } from "./marks";
import { RecentlyAdded, recentlyAdded } from "./recently-added";

export const loadHome = (queryClient: QueryClient): Promise<unknown> =>
  Promise.all([
    loadMyAccess(queryClient),
    ensureQuery(queryClient, memberStatus()),
    ensureQuery(queryClient, getListContentTypesSuspenseQueryOptions()),
    queryClient.infiniteQuery({ ...recentlyAdded, staleTime: "static" }),
  ]);

function YourRequests() {
  const { inProgress, pending, counts } = usePortalMine();
  if (inProgress.length + pending.length === 0) {
    return null;
  }
  return (
    <Tray title="Your Requests" count={counts.inProgress + counts.pending}>
      {[...inProgress, ...pending].map((request) => (
        <MemberRequestRow
          key={request.id}
          request={request}
          href={`/portal/requests/${request.id}`}
        />
      ))}
    </Tray>
  );
}

function NothingRequested() {
  const status = useSuspenseQuery(memberStatus()).data;
  return (
    <div className="mt-6">
      <Empty
        look="sheet"
        action={
          <Button nativeButton={false} render={<Link to="/portal/search" />}>
            Search
          </Button>
        }
      >
        {searchToRequest(status).trim()}
      </Empty>
    </div>
  );
}

function HomeWith({ access }: { access: readonly MediaserversMyAccessRow[] }) {
  const { id, admin } = useAccount();
  const ctx = useMemberContext();
  const mine = usePortalMine();
  const lead = homeLead({ access, mine, lastVisit: useLastVisit(id) });
  return (
    <Page>
      <HomeLead lead={lead} />
      {!admin && (
        <FinishSettingUp
          account={id}
          access={access}
          requested={mine.counts.total > 0}
          gate={ctx.gate}
        />
      )}
      <YourRequests />
      <RecentlyAdded />
      {mine.counts.total === 0 && ctx.gate === "open" && <NothingRequested />}
      <SearchHint account={id} />
    </Page>
  );
}

function MemberHome() {
  return <HomeWith access={useSuspenseQuery(myAccess()).data.rows} />;
}

export function Home() {
  const { admin } = useAccount();
  return admin ? <HomeWith access={[]} /> : <MemberHome />;
}
