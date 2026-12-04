import { useQuery } from "@tanstack/react-query";

import { BellFeed } from "./bell-feed";
import type { Feed } from "./feed";

const countCap = 100;

const countWords = (unread: number) => (unread >= countCap ? "99+" : String(unread));

/** The bell: its feed's unread count, opening what it showed. */
export function Bell({ feed }: { feed: Feed }) {
  const unread = useQuery(feed.unread).data ?? 0;
  return (
    <span className="relative inline-flex">
      <BellFeed
        feed={feed}
        label={unread === 0 ? "Notifications" : `Notifications, ${countWords(unread)} unread`}
      />
      {unread > 0 && (
        <span
          aria-hidden="true"
          className="pointer-events-none absolute -top-0.5 -right-0.5 grid h-4 min-w-4 place-items-center rounded-pill bg-ink px-1 text-[10px] font-title text-on-ink tabular-nums"
        >
          {countWords(unread)}
        </span>
      )}
    </span>
  );
}
