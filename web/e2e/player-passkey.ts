import { type BrowserType, type Response, expect } from "@playwright/test";

import type { Identity, Manifest } from "../harness/manifest.ts";
import { submitPin } from "../harness/sign-in.ts";
import { startupPlayedScript } from "../harness/startup.ts";
import { addVirtualAuthenticator } from "./authenticator.ts";
import { guard } from "./guard.ts";
import { pebbleTrusted } from "./pebble.ts";
import { playerProxy } from "./player.ts";
import { waitForSheets } from "./sheets.ts";
import { signOut } from "./shell.ts";

const passkeyPost = (kind: "registration" | "assertion") => (response: Response) =>
  response.request().method() === "POST" &&
  new RegExp(`/api/v1/passkeys/${kind}/[^/]+$`, "u").test(new URL(response.url()).pathname);

/**
 * The Scenario's player opens https://host in Chromium through the outside
 * dialer, trusting Pebble's root for host, signs in as who, adds a passkey
 * when asked, and signs in again with it.
 */
export async function passkeyAsPlayer(
  chromium: BrowserType,
  m: Manifest,
  player: string,
  host: string,
  who: Identity,
): Promise<void> {
  const spki = await pebbleTrusted(m, player, host);
  const proxy = await playerProxy(m, player);
  const browser = await chromium.launch({
    args: [`--ignore-certificate-errors-spki-list=${spki}`],
  });
  try {
    const origin = `https://${host}`;
    const context = await browser.newContext({
      baseURL: origin,
      // Chromium sends a .localhost name past any proxy unless told not to.
      proxy: { server: proxy.server, bypass: "<-loopback>" },
    });
    const checks = await guard(context, new Set([origin]));
    waitForSheets(context);
    await context.addInitScript({ path: startupPlayedScript });
    const page = await context.newPage();
    await addVirtualAuthenticator(context, page);
    await page.goto("/sign-in");
    expect((await submitPin(page, who.email, who.pin)).status()).toBe(200);

    const prompt = page.getByRole("dialog", {
      name: "Sign in faster here with a passkey",
    });
    const registered = page.waitForResponse(passkeyPost("registration"));
    await prompt.getByRole("button", { name: "Add a passkey" }).click();
    expect((await registered).status()).toBe(201);
    await expect(prompt).toBeHidden();

    const asserted = page.waitForResponse(passkeyPost("assertion"));
    await signOut(page);
    expect((await asserted).status()).toBe(200);
    await expect(page.getByRole("heading", { name: "Home", level: 1 })).toBeVisible();
    await checks();
    await context.close();
  } finally {
    await browser.close();
    await proxy.close();
  }
}
