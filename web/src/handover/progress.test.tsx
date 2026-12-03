import { QueryClientProvider } from "@tanstack/react-query";
import { Suspense } from "react";
import { expect, onTestFinished, test, vi } from "vitest";
import { page } from "vitest/browser";

import type { HandoverProgress as Progress } from "../api/gen/model";
import { getGetHandoverMockHandler } from "../api/gen/query/handover/handover.msw";
import { createQueryClient } from "../api/query-client";
import { renderKit } from "../test/render-kit";
import { worker } from "../test/worker";
import { HandoverProgress } from "./progress";

const heardAt = "2026-11-21T14:00:50.000Z";

const committed = (offered: boolean): Progress => ({
  id: "c0ffee",
  side: "sender",
  stage: "committed",
  peer: "nas",
  self: "home",
  until: heardAt,
  abandon: { since: heardAt, offered },
});

// expect.poll waits on the faked setTimeout, so this looks each real frame.
function shown(text: string): Promise<string | null> {
  const found = page.getByText(text, { exact: false });
  return new Promise((resolve) => {
    const look = () => {
      if (found.elements().length > 0) {
        resolve(found.element().textContent);
      } else {
        requestAnimationFrame(look);
      }
    };
    look();
  });
}

test("the Abandon offer counts the wait from when nas was last heard, to the second", async () => {
  vi.useFakeTimers({
    toFake: ["Date", "setTimeout", "clearTimeout"],
    now: new Date("2026-11-21T14:00:55.000Z"),
  });
  onTestFinished(() => {
    vi.useRealTimers();
  });
  let progress = committed(false);
  worker.use(getGetHandoverMockHandler(() => progress));
  const queryClient = createQueryClient(() => {});
  renderKit(
    <QueryClientProvider client={queryClient}>
      <Suspense>
        <HandoverProgress />
      </Suspense>
    </QueryClientProvider>,
  );
  await shown("home is waiting for nas");

  await vi.advanceTimersByTimeAsync(116_000);
  progress = committed(true);
  await queryClient.refetchQueries();
  // The query's notifications to React wait on a faked setTimeout.
  await vi.advanceTimersByTimeAsync(0);
  expect(await shown("nas hasn't started")).toContain("about 2 minutes");
});
