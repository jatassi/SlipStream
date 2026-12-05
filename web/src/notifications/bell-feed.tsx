import { Suspense, useState } from "react";

import { IconButton } from "../ui/icon-button";
import { Popover } from "../ui/popover";
import { Sheet } from "../ui/sheet";
import { useShell } from "../ui/shell-context";
import { Skeleton } from "../ui/skeleton";
import type { Feed } from "./feed";
import { FeedSheet } from "./feed-sheet";

function Rows({ feed, onFollow }: { feed: Feed; onFollow: () => void }) {
  return (
    <Suspense fallback={<Skeleton label="Loading notifications" shape="rows" lines={2} />}>
      <FeedSheet feed={feed} onFollow={onFollow} />
    </Suspense>
  );
}

/** The bell's button and what it opens: a Popover on the bell, a bottom sheet on phone. */
export function BellFeed({ feed, label }: { feed: Feed; label: string }) {
  const [open, setOpen] = useState(false);
  const close = () => {
    setOpen(false);
  };
  const actions = feed.actions?.(close);
  if (useShell() === "phone") {
    return (
      <>
        <IconButton
          icon="bell"
          label={label}
          onClick={() => {
            setOpen(true);
          }}
        />
        <Sheet fill title="Notifications" actions={actions} open={open} onOpenChange={setOpen}>
          {open && <Rows feed={feed} onFollow={close} />}
        </Sheet>
      </>
    );
  }
  return (
    <Popover
      label="Notifications"
      width={400}
      open={open}
      onOpenChange={setOpen}
      trigger={<IconButton icon="bell" label={label} />}
    >
      <div className="flex max-h-[min(560px,calc(var(--available-height)-32px))] flex-col gap-3">
        <div className="flex items-center justify-between gap-2">
          <h2 className="text-body font-title">Notifications</h2>
          {actions}
        </div>
        <div className="-mx-4 min-h-0 overflow-y-auto overscroll-contain px-4">
          <Rows feed={feed} onFollow={close} />
        </div>
      </div>
    </Popover>
  );
}
