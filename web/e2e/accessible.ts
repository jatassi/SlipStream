import { AxeBuilder } from "@axe-core/playwright";
import { type Page, expect } from "@playwright/test";

import { untilStill } from "./still.ts";
import { scrollPageTo } from "./scroll.ts";

const wcag = ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22a", "wcag22aa"];

export async function expectAccessible(page: Page): Promise<void> {
  // A pointer left over a hover target opens its tooltip while axe runs, and
  // axe then measures the tooltip mid-fade.
  await page.mouse.move(0, 0);
  // A dialog still fading out measures its buttons against the page.
  await untilStill(page);
  // A row scrolled under the phone's fixed top bar fails target-size,
  // wherever the last click left the page.
  await scrollPageTo(page, 0);
  // axe ignores backdrop-filter, so it blends the page through a frosted
  // surface at full brightness, where the browser dims it to under half first.
  // It measures each frosted surface as the solid tone the frost stands for.
  await page.evaluate(() => {
    const solid = document.createElement("style");
    solid.id = "axe-solid";
    solid.textContent =
      ':is([data-role="float"], [data-role="toast"], [data-role="dialog"], [data-role="sheet"], [data-role="m-topbar"], [data-role="m-tabbar"]) { background: var(--tone) !important; }';
    document.head.append(solid);
  });
  const { violations } = await new AxeBuilder({ page }).withTags(wcag).analyze();
  await page.evaluate(() => {
    document.querySelector("#axe-solid")?.remove();
  });
  const found = violations.map(
    (violation) =>
      `${violation.id}: ${violation.nodes.map((node) => node.target.join(" ")).join(", ")}`,
  );
  expect(found, `axe on ${page.url()}`).toEqual([]);
}
