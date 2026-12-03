import { useSuspenseInfiniteQuery, useSuspenseQuery } from "@tanstack/react-query";
import { Link, useRouter } from "@tanstack/react-router";
import type { MouseEvent, ReactNode } from "react";

import { Button } from "../../ui/button";
import { Empty } from "../../ui/empty";
import { NextOnScroll } from "../../ui/next-on-scroll";
import { Tray } from "../../ui/tray";
import { memberStatus } from "../context";
import { MemberRequestRow } from "../request-row";
import { searchToRequest } from "../search/library-grid";
// oxlint-disable-next-line import/max-dependencies -- the rows draw each Request, their paging, and the empty Mine with its way to Search
import { type RequestsParams, requestPages, requestView } from "./lists";

const plainClick = (event: MouseEvent) =>
  event.button === 0 && !event.metaKey && !event.ctrlKey && !event.shiftKey && !event.altKey;

/**
 * Opens a row's link in the app rather than loading the page again. The
 * kit's row is an anchor whose open handler gets no event.
 */
function InApp({ children }: { children: ReactNode }) {
  const router = useRouter();
  const open = (event: MouseEvent) => {
    const href =
      event.target instanceof Element ? event.target.closest("a")?.getAttribute("href") : null;
    if (href === null || href === undefined || !plainClick(event)) {
      return;
    }
    event.preventDefault();
    void router.navigate({ href });
  };
  // oxlint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-static-element-interactions -- every click it handles lands on an anchor, which keeps its own keyboard and role
  return <div onClick={open}>{children}</div>;
}

/** One view's Requests in a tray, the next page on scroll or a retry row when it failed. */
export function Rows({ params }: { params: RequestsParams }) {
  const pages = useSuspenseInfiniteQuery(requestPages(params));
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
    <InApp>
      <Tray title={requestView(params.view).label}>
        {rows.map((request) => (
          <MemberRequestRow
            key={request.id}
            request={request}
            href={`/portal/requests/${request.id}`}
          />
        ))}
      </Tray>
      {more}
    </InApp>
  );
}

/** Mine with no Request at all, and the way to make one. */
export function NothingRequested() {
  const status = useSuspenseQuery(memberStatus()).data;
  return (
    <Empty
      look="sheet"
      action={
        <Button nativeButton={false} render={<Link to="/portal/search" />}>
          Search
        </Button>
      }
    >
      {`You haven't requested anything yet.${searchToRequest(status)}`}
    </Empty>
  );
}
