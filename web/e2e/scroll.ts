import type { Page } from "@playwright/test";

// The desktop shell scrolls its panel and the phone shell the window. Each
// helper scrolls whichever the page has, by the panel's scroll-restoration id.
const panel = '[data-scroll-restoration-id="panel"]';

/** Scrolls the page to a position, or to its end. */
export async function scrollPageTo(page: Page, to: number | "end"): Promise<void> {
  await page.evaluate(
    ([selector, top]) => {
      const root = document.querySelector(selector) ?? document.documentElement;
      root.scrollTo(0, top === "end" ? root.scrollHeight : top);
    },
    [panel, to] as const,
  );
}

/** Scrolls the page down by a distance, and says whether it moved. */
export function scrollPageBy(page: Page, top: number): Promise<boolean> {
  return page.evaluate(
    ([selector, by]) => {
      const root = document.querySelector(selector) ?? document.documentElement;
      const before = root.scrollTop;
      root.scrollBy(0, by);
      return root.scrollTop !== before;
    },
    [panel, top] as const,
  );
}

/** How far the page scrolls, and how far it has scrolled. */
export function pageScroll(page: Page): Promise<{ top: number; height: number }> {
  return page.evaluate((selector) => {
    const root = document.querySelector(selector) ?? document.documentElement;
    return { top: root.scrollTop, height: root.scrollHeight };
  }, panel);
}
