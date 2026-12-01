import { AxeBuilder } from "@axe-core/playwright";
import { type Page, expect } from "@playwright/test";

import { untilStill } from "./still.ts";
import { scrollPageTo } from "./scroll.ts";

const wcag = ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22a", "wcag22aa"];

export async function expectAccessible(page: Page): Promise<void> {
  // A dialog still fading out measures its buttons against the page.
  await untilStill(page);
  // A row scrolled under the phone's fixed top bar fails target-size,
  // wherever the last click left the page.
  await scrollPageTo(page, 0);
  const { violations } = await new AxeBuilder({ page }).withTags(wcag).analyze();
  const found = violations.map(
    (violation) =>
      `${violation.id}: ${violation.nodes.map((node) => node.target.join(" ")).join(", ")}`,
  );
  expect(found, `axe on ${page.url()}`).toEqual([]);
}
