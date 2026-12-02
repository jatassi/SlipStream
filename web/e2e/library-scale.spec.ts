import type { Page } from "@playwright/test";

import { expect, test } from "./fixtures.ts";
import { pageScroll } from "./scroll.ts";

// A trace records every frame of the scroll, which would add to the tasks it measures.
test.use({ scenario: "scale", launchSeconds: 1500, trace: "off" });
test.describe.configure({ timeout: 300_000 });

declare global {
  interface Window {
    firstPoster: number | undefined;
    longTasks: number[];
  }
}

// The spec's budget, which this test measures and reports.
const budget = { libraryMs: 500, firstPosterMs: 1500, longestTaskMs: 50 };

// Records when the kit first draws a poster and every main-thread task over 50 ms.
function watch() {
  window.longTasks = [];
  new PerformanceObserver((list) => {
    window.longTasks.push(...list.getEntries().map((entry) => entry.duration));
  }).observe({ type: "longtask", buffered: true });
  new MutationObserver((records) => {
    const drawn = records.some(
      ({ target }) =>
        target instanceof Element &&
        target.matches("[data-work-id] [role='img'][data-state='ready']"),
    );
    if (drawn) {
      window.firstPoster ??= performance.now();
    }
  }).observe(document, { subtree: true, attributeFilter: ["data-state"] });
}

// Scrolls the page as a wheel does, 600 px a frame, on the compositor thread.
// window.scrollBy in a frame callback sometimes never returns on a CI runner:
// the renderer's main thread waits on a lock with every other thread idle.
async function scrollToEnd(page: Page) {
  const { width, height } = await page.evaluate(() => ({
    width: window.innerWidth,
    height: window.innerHeight,
  }));
  const distance = (await pageScroll(page)).height;
  const cdp = await page.context().newCDPSession(page);
  await cdp.send("Input.synthesizeScrollGesture", {
    x: width / 2,
    y: height / 2,
    yDistance: -distance,
    speed: 36_000,
    gestureSourceType: "mouse",
    preventFling: true,
  });
  await cdp.detach();
}

// Chromium alone reports long tasks.
test("a Library of 20,000 Works paints its first poster and scrolls end to end @cdp @alone", async ({
  adminPage: page,
  world,
}, testInfo) => {
  const started = performance.now();
  const library = await world.api("GET", "/api/v1/library");
  const libraryMs = performance.now() - started;
  expect(library.status).toBe(200);

  await page.addInitScript(watch);
  await page.goto("/library/movie");
  await expect(page.getByRole("main").getByRole("heading", { level: 2 }).first()).toBeVisible();
  await expect
    .poll(() => page.evaluate(() => window.firstPoster), { timeout: 30_000 })
    .toBeDefined();
  const firstPosterMs = await page.evaluate(() => window.firstPoster ?? Number.NaN);

  await page.evaluate(() => {
    window.longTasks = [];
  });
  await scrollToEnd(page);
  const longTasks = await page.evaluate(() => window.longTasks);
  const measured = {
    libraryMs: Math.round(libraryMs),
    firstPosterMs: Math.round(firstPosterMs),
    longTasks: longTasks.length,
    longestTaskMs: Math.round(Math.max(0, ...longTasks)),
  };
  await testInfo.attach("scale", {
    body: JSON.stringify({ budget, measured }, null, 2),
    contentType: "application/json",
  });
  for (const [key, value] of Object.entries(measured)) {
    testInfo.annotations.push({ type: key, description: String(value) });
  }
  await expect(page.getByRole("main").getByRole("listitem").last()).toBeVisible();
});
