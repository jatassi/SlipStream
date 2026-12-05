import { useQueryClient, useSuspenseInfiniteQuery, useSuspenseQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useEffect, useRef, useState } from "react";

import { durationWords } from "../format";
import { Button } from "../ui/button";
import { Empty } from "../ui/empty";
import { PlainTime } from "../ui/relative-time";
import type { Feed, FeedRowView } from "./feed";

const look = "flex flex-col gap-0.5 rounded-field px-3 py-2";

function FeedRow({
  row,
  unread,
  onFollow,
}: {
  row: FeedRowView;
  unread: boolean;
  onFollow: () => void;
}) {
  const body = (
    <>
      <span className="flex items-baseline gap-2">
        {unread && (
          <span className="size-1.5 shrink-0 self-center rounded-pill bg-text">
            <span className="sr-only">Unread</span>
          </span>
        )}
        <span className="min-w-0 flex-1 font-strong text-text">{row.title}</span>
        <span className="shrink-0 text-small text-muted">
          <PlainTime at={row.at} form="clock" />
        </span>
      </span>
      {row.line !== "" && <span className="text-small text-muted">{row.line}</span>}
    </>
  );
  if (row.link === null) {
    return (
      <li>
        <div className={look}>{body}</div>
      </li>
    );
  }
  return (
    <li>
      {row.link.kind === "page" ? (
        <a href={row.link.href} onClick={onFollow} className={`${look} hover:bg-btn2`}>
          {body}
        </a>
      ) : (
        <Link to={row.link.to} onClick={onFollow} className={`${look} hover:bg-btn2`}>
          {body}
        </Link>
      )}
    </li>
  );
}

/** Marks every row the first page shows as read, once, after it renders. */
function useSeen(feed: Feed, newest: number | undefined) {
  const queryClient = useQueryClient();
  const posted = useRef(false);
  useEffect(() => {
    if (newest === undefined || posted.current) {
      return;
    }
    posted.current = true;
    void feed.seen(queryClient, newest);
  }, [feed, newest, queryClient]);
}

function EmptyFeed({ feed }: { feed: Feed }) {
  const keptFor = useSuspenseQuery(feed.keptFor).data;
  return <Empty look="inline">No notifications in the last {durationWords(keptFor)}.</Empty>;
}

/**
 * What the bell showed, newest first. Opening it marks what it shows as read,
 * and following a row's link closes it. A row unread when the list opened
 * keeps its dot until it closes, though the mark has since passed it.
 */
export function FeedSheet({ feed, onFollow }: { feed: Feed; onFollow: () => void }) {
  const { data, hasNextPage, fetchNextPage, isFetchingNextPage } = useSuspenseInfiniteQuery(
    feed.pages,
  );
  const rows = data.pages.flatMap((page) => page.rows);
  const [unreadAtOpen] = useState(
    () => new Set(rows.filter((row) => row.unread).map((row) => row.seq)),
  );
  useSeen(feed, rows[0]?.seq);
  if (rows.length === 0) {
    return <EmptyFeed feed={feed} />;
  }
  return (
    <div className="flex flex-col gap-3">
      <ul aria-label="Notifications" className="-mx-3 flex flex-col">
        {rows.map((row) => (
          <FeedRow
            key={row.seq}
            row={row}
            unread={row.unread || unreadAtOpen.has(row.seq)}
            onFollow={onFollow}
          />
        ))}
      </ul>
      {hasNextPage && (
        <div>
          <Button
            busy={isFetchingNextPage}
            onClick={() => {
              void fetchNextPage();
            }}
          >
            Show older notifications
          </Button>
        </div>
      )}
    </div>
  );
}
