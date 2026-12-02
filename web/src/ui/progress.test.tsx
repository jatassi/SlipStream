import { expect, test } from "vitest";
import { page } from "vitest/browser";

import { renderKit } from "../test/render-kit";
import { ProgressBar, ProgressCell, percentOf } from "./progress";

test("a bar is a named progressbar, live or settled", async () => {
  renderKit(
    <>
      <ProgressBar label="Downloading Dune" value={42} motion="live" />
      <ProgressBar label="Paused Dune" value={42} motion="settled" />
    </>,
  );
  for (const name of ["Downloading Dune", "Paused Dune"]) {
    const bar = page.getByRole("progressbar", { name });
    // oxlint-disable-next-line no-await-in-loop -- one bar at a time names the one that fails
    await expect.element(bar).toHaveAttribute("aria-valuenow", "42");
    expect(bar.element().textContent).toBe("");
  }
});

test("a cell reads its amount, the percent unless named, then its note", async () => {
  const cells = [
    renderKit(<ProgressCell label="Downloading Dune" value={42} motion="live" note="2 min left" />),
    renderKit(
      <ProgressCell
        label="Backlog search progress"
        value={25}
        motion="live"
        amount="3 of 12 searches"
        note="home"
      />,
    ),
  ];
  await expect
    .element(page.getByRole("progressbar", { name: "Downloading Dune" }))
    .toBeInTheDocument();
  expect(cells.map((cell) => cell.textContent)).toEqual(["42%2 min left", "3 of 12 searcheshome"]);
});

test("a percent is floored, and an empty total reads as the caller says", () => {
  expect([
    percentOf(999, 1000, 0),
    percentOf(1000, 1000, 0),
    percentOf(0, 0, 0),
    percentOf(0, 0, 100),
  ]).toEqual([99, 100, 0, 100]);
});
