import "../styles.css";

import { faker } from "@faker-js/faker";
import { afterAll, beforeAll, beforeEach, onTestFinished, vi } from "vitest";
import { commands } from "vitest/browser";

import { writePref } from "../shell/prefs";
import { thisPage } from "../shell/reload";
import { resetPage } from "../shell/store";
import { unmountApps } from "./render-app";
import { restoreViewport } from "./viewport";
import { worker } from "./worker";

declare module "vitest/browser" {
  interface BrowserCommands {
    emulateReducedMotion: (reduce: boolean) => Promise<void>;
    drag: (from: string, to: string) => Promise<void>;
    parkPointer: () => Promise<void>;
    swipe: (
      from: { selector: string; at: readonly [number, number] },
      by: readonly [number, number],
      finger: boolean,
    ) => Promise<void>;
    wheel: (
      over: { selector: string; at: readonly [number, number] },
      deltaY: number,
    ) => Promise<void>;
    pinch: (
      centre: { selector: string; at: readonly [number, number] },
      from: number,
      to: number,
    ) => Promise<void>;
  }
}

beforeAll(async () => {
  await worker.start({
    quiet: true,
    onUnhandledFrame: "error",
  });
});

let shipped: readonly Element[] = [];
let reloaded = false;

beforeAll(() => {
  shipped = [...document.body.children];
});

// Every test file runs in the one page its worker loaded, so a test ends by
// putting the page back as a load finds it, and fails when it leaves behind
// what that can't undo.
function leaveThePageAsLoaded() {
  resetPage();
  const left = [...document.body.children].filter((element) => !shipped.includes(element));
  for (const element of left) {
    element.remove();
  }
  const leaks = [
    left.length > 0 && `${left.length} element(s) left in the body after the apps unmounted`,
    vi.isFakeTimers() && "fake timers still on: end them with vi.useRealTimers()",
    reloaded && "the page reloaded: stand in for thisPage.reload in a test that expects it",
  ].filter((leak) => leak !== false);
  vi.useRealTimers();
  reloaded = false;
  if (leaks.length > 0) {
    throw new Error(`The test leaks into the next one: ${leaks.join("; ")}.`);
  }
}

// onTestFinished hooks run last-registered first: a test's own hooks release
// held requests, then its apps settle and unmount, then its handlers go, and
// last the page goes back as it loaded.
beforeEach(async () => {
  onTestFinished(leaveThePageAsLoaded);
  vi.spyOn(thisPage, "reload").mockImplementation(() => {
    reloaded = true;
  });
  await commands.parkPointer();
  onTestFinished(restoreViewport);
  faker.seed(6);
  writePref("startupPlayed", true);
  writePref("sidebarCollapsed", false);
  writePref("startupOff", false);
  writePref("lastEmail", "");
  writePref("showHiddenFolders", false);
  writePref("libraryViews", {});
  onTestFinished(() => {
    worker.resetHandlers();
  });
  onTestFinished(unmountApps);
});

afterAll(async () => {
  await worker.stop();
});
