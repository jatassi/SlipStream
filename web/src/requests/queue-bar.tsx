import { countWords } from "../format";
import { BulkBar } from "../ui/bulk-bar";
import { Button } from "../ui/button";
import { NextOnScroll } from "../ui/next-on-scroll";
import { useShell } from "../ui/shell-context";
import { DenyDialog } from "./deny-dialog";
import type { QueuePicks } from "./use-queue-picks";

const anyRequest = { one: "Request", many: "Requests" } as const;

/** The batch bar over the picked Requests, with the Deny dialog it opens. */
export function QueueBar({ picks }: { picks: QueuePicks }) {
  return (
    <BulkBar
      of="Requests"
      summary={`${countWords(picks.picked.length, anyRequest)} selected`}
      actions={picks.actions}
      onSelectAll={picks.toggleAll}
      onDone={picks.clear}
    >
      <DenyDialog ids={picks.denying} onClose={picks.stopDenying} onDenied={picks.denied} />
    </BulkBar>
  );
}

/** The next page: Load more on a desktop, loaded on scroll on a phone. */
export function QueueMore({ busy, onNext }: { busy: boolean; onNext: () => void }) {
  return useShell() === "phone" ? (
    <NextOnScroll onNext={onNext} />
  ) : (
    <div className="mt-4 flex justify-center">
      <Button busy={busy} onClick={onNext}>
        Load more
      </Button>
    </div>
  );
}
