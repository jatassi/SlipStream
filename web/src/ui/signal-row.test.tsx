import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { page } from "vitest/browser";

import { renderKit } from "../test/render-kit";
import { SignalRow } from "./signal-row";

const local = (hour: number, minute: number) => new Date(2026, 10, 19, hour, minute).toISOString();

beforeEach(() => {
  vi.useFakeTimers({ toFake: ["Date"], now: new Date(2026, 10, 19, 12, 0) });
});
afterEach(() => {
  vi.useRealTimers();
});

test("a word before the time reads with it", async () => {
  renderKit(
    <SignalRow
      signal="warn"
      chip="Warning"
      subject="D:"
      verdict="Free up space."
      timeLead="since"
      at={local(14, 5)}
    >
      <p>Free 18 GB</p>
    </SignalRow>,
  );
  await expect
    .element(page.getByRole("button", { name: "Warning D: Free up space. since 2:05 PM" }))
    .toBeVisible();
});
