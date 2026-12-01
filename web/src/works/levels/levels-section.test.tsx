import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import type { FilesState, WorksItem, WorksWorkView } from "../../api/gen/model";
import { longShelf } from "../../test/anthology";
import { frames } from "../../test/frames";
import { renderApp } from "../../test/render-app";
import { scrollPageBy } from "../../test/scroll";
import { shelfCells } from "../../test/shelf-cells";
import { workServer } from "../../test/work-server";

const volumeOf = (item: WorksItem) => longShelf.levels.findIndex(({ id }) => id === item.levelId);
const withdrawn = "2026-10-01T00:00:00Z";
const withdraw = <T extends object>(entry: T) => ({ ...entry, withdrawnAt: withdrawn });

// Each test opens its own Work, since a page remembers its open levels for the session.
function open(
  stateOf: (item: WorksItem) => FilesState | undefined,
  given: WorksWorkView = longShelf,
) {
  const work = { ...given, id: crypto.randomUUID() };
  const server = workServer({ work, startCells: shelfCells(work, stateOf) });
  renderApp({ path: `/works/${work.id}`, handlers: server.handlers });
}

const levels = () => page.getByRole("region", { name: "Volumes" });
const header = (label: string) => levels().getByRole("button", { name: label, exact: true });
const drawnRows = () => document.querySelectorAll("[data-index]").length;

test("a 1,200-Item Work with every level open draws only the rows near the view, and an Item's Details shows its own fields", async () => {
  open(() => "missing");
  await expect.element(header("Volume 1")).toHaveAttribute("aria-expanded", "true");
  await expect.element(levels().getByRole("switch", { name: "Monitor V01S01" })).toBeVisible();
  expect(longShelf.items).toHaveLength(1200);
  expect(drawnRows()).toBeGreaterThan(10);
  expect(drawnRows()).toBeLessThan(60);

  await userEvent.click(levels().getByRole("button", { name: "More actions for V01S02" }));
  await userEvent.click(page.getByRole("menuitem", { name: "Details" }));
  await expect
    .element(page.getByRole("dialog", { name: "V01S02 Story V01S02" }))
    .toHaveTextContent("V01S02 Story V01S02PublishedJanuary 3, 2020Fixture source ID: v1s2");
});

async function scrollTo(locator: ReturnType<typeof page.getByRole>) {
  for (let step = 0; step < 80 && locator.elements().length === 0; step++) {
    scrollPageBy(400);
    // oxlint-disable-next-line no-await-in-loop -- each step scrolls from where the last one drew
    await frames(2);
  }
}

test("a withdrawn Item with a file stays at the end of its level, and Items withdrawn with their level trail under a header that counts them", async () => {
  const [gone] = longShelf.items;
  const volumeTwo = longShelf.levels[1];
  const work: WorksWorkView = {
    ...longShelf,
    levels: longShelf.levels.map((level) => (level === volumeTwo ? withdraw(level) : level)),
    items: longShelf.items.map((item) =>
      item === gone || volumeOf(item) === 1 ? withdraw(item) : item,
    ),
  };
  open((item) => {
    if (item.id === gone?.id || volumeOf(item) === 1) {
      return "met";
    }
    return volumeOf(item) === 0 ? "missing" : "unreleased";
  }, work);

  const goneRow = levels().getByText("No longer listed by Fixture source").first();
  await scrollTo(goneRow);
  await expect
    .element(levels())
    .toMatchTextContent(
      /V01S49Story V01S49.*V01S01Story V01S01No longer listed by Fixture source/u,
    );
  expect(levels().getByRole("switch", { name: "Monitor V01S01" }).elements()).toHaveLength(0);
  const trailing = levels().getByRole("heading", {
    name: "No longer listed by Fixture source 49 Met 49 stories",
  });
  await scrollTo(trailing);
  await expect
    .element(levels())
    .toMatchTextContent(/Not monitoredNo longer listed by Fixture source49 stories$/u);
});
