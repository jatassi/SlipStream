import { type BrowserContext, type Locator, type Page, expect } from "@playwright/test";

// The kit's sheets, and a menu or select that UI SDK presents as a sheet. A
// closed select stays in the page, hidden, and takes no tap.
const sheets =
  '[data-role="sheet"]:not([data-ending-style], [data-closed]), [data-presentation="sheet"]:not([data-ending-style], [data-closed])';
// A modal sheet or dialog still sliding or fading away.
const leaving = '[aria-modal="true"][data-ending-style]';

// A sheet that a finger scrolls takes no tap until it rests, and a click
// that lands meanwhile scrolls it away. One taller than the screen is tried
// below the screen's top, and one that starts closing meanwhile takes no tap.
// A sheet whose content changes moves to its new height only in the frame
// after, once UI SDK measures it, and script before then reads the old
// place. Playwright reads that move as an unstable target, and its retry
// scrolls the sheet's viewport, which closes the sheet. So the sheet rests
// only where two frames in a row find it.
async function rests(open: Locator): Promise<void> {
  await open.evaluateAll(
    (popups, selector) =>
      new Promise<void>((resolve) => {
        const sheet = popups.at(-1);
        let before: number | undefined;
        const hit = () => {
          if (sheet === undefined || !sheet.matches(selector) || !sheet.isConnected) {
            resolve();
            return;
          }
          const { x, y, width } = sheet.getBoundingClientRect();
          if (
            y === before &&
            sheet.contains(document.elementFromPoint(x + width / 2, Math.max(y, 0) + 24))
          ) {
            resolve();
          } else {
            before = y;
            requestAnimationFrame(hit);
          }
        };
        requestAnimationFrame(hit);
      }),
    sheets,
  );
}

// A sheet slides up from below the screen as it opens. Under load the page can
// stall before the slide starts, and Playwright's stable check reads the frames
// either side of the stall as a sheet at rest, so it presses a row that is
// still sliding and the release lands beside it. A person waits for the sheet.
// UI SDK swallows a press anywhere over a modal sheet or dialog that is still
// leaving, so a press on the page it uncovers waits for it to go too.
async function arrive(page: Page): Promise<void> {
  await expect(page.locator(leaving)).toHaveCount(0);
  const open = page.locator(sheets);
  await expect(open.and(page.locator("[data-starting-style]"))).toHaveCount(0);
  // A sheet that a finger scrolls also runs animations on its scroll, a spinner
  // in a sheet repeats forever and a paused one waits, so only the motion that
  // runs to an end is waited out.
  await open.evaluateAll(async (popups) => {
    await Promise.allSettled(
      popups
        .flatMap((popup) => popup.getAnimations({ subtree: true }))
        .filter(
          (animation) =>
            animation.timeline === document.timeline &&
            animation.playState === "running" &&
            animation.effect?.getComputedTiming().iterations !== Infinity,
        )
        .map((animation) => animation.finished),
    );
  });
  await rests(open);
}

export function waitForSheets(context: BrowserContext): void {
  const newPage = context.newPage.bind(context);
  context.newPage = async () => {
    const page = await newPage();
    await page.addLocatorHandler(page.locator(`${sheets}, ${leaving}`).last(), () => arrive(page), {
      noWaitAfter: true,
    });
    return page;
  };
}
