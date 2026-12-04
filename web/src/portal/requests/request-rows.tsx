import { useSuspenseInfiniteQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";

import { Button } from "../../ui/button";
import { Empty } from "../../ui/empty";
import { NextOnScroll } from "../../ui/next-on-scroll";
import { usePortalMine } from "../mine";
import { MemberRequestRow } from "../request-row";
import { RequestTray } from "../request-tray";
import { type RequestsParams, requestPages, requestView } from "./lists";

/** One view's Requests in a tray, the next page on scroll or a retry row when it failed. */
export function Rows({ params }: { params: RequestsParams }) {
  const pages = useSuspenseInfiniteQuery(requestPages(params));
  const { counts } = usePortalMine();
  const rows = pages.data.pages.flatMap((page) => page.rows);
  const next = () => {
    void pages.fetchNextPage();
  };
  if (rows.length === 0) {
    return <Empty look="sheet">{requestView(params.view).none}</Empty>;
  }
  const more =
    pages.hasNextPage &&
    (pages.isFetchNextPageError ? (
      <Empty
        look="row"
        action={
          <Button busy={pages.isFetchingNextPage} onClick={next}>
            Try again
          </Button>
        }
      >
        The next page didn&apos;t load.
      </Empty>
    ) : (
      <NextOnScroll onNext={next} />
    ));
  return (
    <>
      <RequestTray
        title={params.scope === "mine" ? "Your Requests" : "Everyone's Requests"}
        {...(params.scope === "mine" && { count: counts[requestView(params.view).count] })}
      >
        {rows.map((request) => (
          <MemberRequestRow key={request.id} request={request} />
        ))}
      </RequestTray>
      {more}
    </>
  );
}

/** Mine with no Request at all, and the way to make one. */
export function NothingRequested() {
  return (
    <Empty
      look="sheet"
      action={
        <Button nativeButton={false} render={<Link to="/portal/search" />}>
          Search
        </Button>
      }
    >
      You haven&apos;t requested anything yet.
    </Empty>
  );
}
