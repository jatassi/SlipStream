import { expect } from "vitest";
import type { Locator } from "vitest/browser";

/**
 * Waits for a closed dialog to leave. It keeps the page inert until its exit
 * ends, and a press before then is lost.
 */
export async function dialogGone(dialog: Locator) {
  await expect.element(dialog).not.toBeInTheDocument();
  await expect
    .poll(() => document.querySelector('[role="dialog"][inert], [role="alertdialog"][inert]'))
    .toBeNull();
}
