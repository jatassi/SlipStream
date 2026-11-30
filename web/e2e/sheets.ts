import { type BrowserContext, type Page, expect } from "@playwright/test";

// The kit's sheets, and a menu or select that UI SDK presents as a sheet.
const sheets =
  '[data-role="sheet"]:not([data-ending-style]), [data-presentation="sheet"]:not([data-ending-style])';

// A sheet slides up from below the screen as it opens. Under load the page can
// stall before the slide starts, and Playwright's stable check reads the frames
// either side of the stall as a sheet at rest, so it presses a row that is
// still sliding and the release lands beside it. A person waits for the sheet.
// A closing sheet is left alone: nobody presses it, and waiting out its slide
// lets a toast shown as it closes time out unseen.
async function arrive(page: Page): Promise<void> {
  const open = page.locator(sheets);
  await expect(open.and(page.locator("[data-starting-style]"))).toHaveCount(0);
  // A sheet that a finger scrolls also runs animations on its scroll, which
  // never finish, so only the time-based ones are waited out.
  await open.evaluateAll(async (popups) => {
    await Promise.allSettled(
      popups
        .flatMap((popup) => popup.getAnimations({ subtree: true }))
        .filter((animation) => animation.timeline === document.timeline)
        .map((animation) => animation.finished),
    );
  });
  // A sheet that a finger scrolls takes no tap until it rests, and a click
  // that lands meanwhile scrolls it away.
  await open.last().evaluate(
    (sheet) =>
      new Promise<void>((resolve) => {
        const hit = () => {
          const { x, y, width } = sheet.getBoundingClientRect();
          if (sheet.contains(document.elementFromPoint(x + width / 2, y + 24))) {
            resolve();
          } else {
            requestAnimationFrame(hit);
          }
        };
        hit();
      }),
  );
}

export function waitForSheets(context: BrowserContext): void {
  const newPage = context.newPage.bind(context);
  context.newPage = async () => {
    const page = await newPage();
    await page.addLocatorHandler(page.locator(sheets).last(), () => arrive(page), {
      noWaitAfter: true,
    });
    return page;
  };
}
