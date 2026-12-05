import { expect, onTestFinished, test, vi } from "vitest";
import { page } from "vitest/browser";

import { frames } from "../test/frames";
import { renderKit } from "../test/render-kit";
import { BulkBar } from "./bulk-bar";
import { dismissToast, toast } from "./toast";
import { Toasts } from "./toasts";

function useFakeClock() {
  vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout", "Date"] });
  onTestFinished(() => {
    vi.useRealTimers();
  });
}

function show(...args: Parameters<typeof toast>) {
  const id = toast(...args);
  onTestFinished(() => {
    dismissToast(id);
  });
}

const notifications = () => page.getByRole("region", { name: "Messages" });

// Polling advances a fake clock, so timed checks wait real frames for any exit
// animation to finish and then look once.
const settle = () => frames(30);

const shown = (message: string) => notifications().getByText(message).query() !== null;

test("a toast is gone after 2.8s", async () => {
  renderKit(<Toasts />);
  useFakeClock();
  show("Search started");

  await vi.advanceTimersByTimeAsync(2799);
  await settle();
  expect(shown("Search started")).toBe(true);
  await vi.advanceTimersByTimeAsync(1);
  await settle();
  expect(shown("Search started")).toBe(false);
});

test("a toast with an action stays until it is acted on", async () => {
  renderKit(<Toasts />);
  useFakeClock();
  const onClick = vi.fn<() => void>();
  show("Removed 3 torrents", { action: { label: "Undo", onClick } });

  await vi.advanceTimersByTimeAsync(60_000);
  await settle();
  expect(shown("Removed 3 torrents")).toBe(true);
  notifications()
    .getByRole("button", { name: "Undo" })
    .element()
    .dispatchEvent(new MouseEvent("click", { bubbles: true }));
  expect(onClick).toHaveBeenCalledOnce();
});

test("a toast rises above a bulk bar stuck to the bottom of the view", async () => {
  renderKit(
    <>
      <div className="fixed inset-0 overflow-y-auto">
        <div className="h-[3000px]" />
        <BulkBar
          of="Works"
          summary="3 films selected"
          actions={[]}
          onSelectAll={() => {}}
          onDone={() => {}}
        />
      </div>
      <Toasts />
    </>,
  );
  show("Search started");
  await frames(40);

  const bar = page
    .getByRole("toolbar", { name: "Selected Works" })
    .element()
    .getBoundingClientRect();
  const message = notifications().getByText("Search started").element().getBoundingClientRect();
  expect(message.bottom).toBeLessThanOrEqual(bar.top);
});
