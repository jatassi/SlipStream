import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import type { ReachabilityRelaySetup } from "../../api/gen/model";
import { needsRelayCard, plexExposureId, relaySetup, relaySetupServer } from "../../test/relay";
import { remoteAccessServer, wanted } from "../../test/remote-access";
import { renderApp } from "../../test/render-app";

function openDialog(answers: readonly ReachabilityRelaySetup[]) {
  const server = relaySetupServer(answers);
  renderApp({
    path: "/nodes/remote-access",
    handlers: [...remoteAccessServer(wanted(needsRelayCard)).handlers, ...server.handlers],
  });
  return server;
}

const dialog = () => page.getByRole("dialog", { name: "Set up a Relay Node" });
const step = (label: string) => dialog().getByRole("listitem").filter({ hasText: label });

const check = (verdict: "mixed" | "only") => ({
  name: "slipstream.example.com",
  verdict,
  want: { a: "198.51.100.8", aaaa: "2001:db8:8::8" },
  seen: [
    { type: "a" as const, value: "198.51.100.8", ttlSeconds: 300, relay: true },
    ...(verdict === "mixed"
      ? [{ type: "a" as const, value: "203.0.113.4", ttlSeconds: 300, relay: false }]
      : []),
  ],
});

test("the DNS step reads the name again every recheckMs and moves on once it names only the Relay Node", async () => {
  const server = openDialog([
    relaySetup({ dns: check("mixed"), recheckMs: 200 }),
    relaySetup({ dns: check("only"), recheckMs: 200 }),
  ]);
  await userEvent.click(page.getByRole("button", { name: "Set up a Relay Node", exact: true }));
  await expect.element(step("Set the name's DNS records")).toHaveAttribute("aria-current", "step");
  const before = server.advance();
  await expect.element(step("Get the certificate")).toHaveAttribute("aria-current", "step");
  expect(server.reads()).toBeGreaterThan(before);
});

const plex = (writes: boolean) => ({
  exposure: plexExposureId,
  server: "Living room Plex",
  urls: ["http://198.51.100.8:32400", "http://[2001:db8:8::8]:32400"],
  listed: false,
  writes,
});

test.each([
  { writes: false, manual: "http://198.51.100.8:32400,http://[2001:db8:8::8]:32400", adds: 0 },
  { writes: true, manual: undefined, adds: 1 },
])(
  "the Plex step shows the URLs to add by hand only while SlipStream can't write them (writes $writes)",
  async ({ writes, manual, adds }) => {
    openDialog([relaySetup({ exposures: [], plex: [plex(writes)] })]);
    await userEvent.click(page.getByRole("button", { name: "Remote access options" }));
    await userEvent.click(page.getByRole("menuitem", { name: "Set up a Relay Node…" }));
    const plexStep = step("Add it to Plex");
    await expect.element(plexStep).toBeVisible();
    const field = plexStep.getByRole("textbox", { name: "Custom server access URLs" });
    if (manual === undefined) {
      await expect.element(field).not.toBeInTheDocument();
    } else {
      await expect.element(field).toHaveValue(manual);
    }
    expect(plexStep.getByRole("button", { name: "Add it", exact: true }).elements()).toHaveLength(
      adds,
    );
  },
);
