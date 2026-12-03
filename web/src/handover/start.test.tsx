import { HttpResponse, http } from "msw";
import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import type { HandoverPreview } from "../api/gen/model";
import { noPasskeys, startedAt } from "../test/handlers";
import { ids, threeNodes } from "../test/landing";
import { nodeSystems } from "../test/node-system";
import { homeSystem } from "../test/nodes";
import { renderApp } from "../test/render-app";

const ready: HandoverPreview = {
  case: "ready",
  asks: [],
  tells: { offline: [], onlyOnTarget: false, timeZone: false },
  details: {
    targetVersion: "2.5.0",
    targetFree: 40e9,
    need: 1.1e9,
    allConnect: true,
    mediaServers: [],
    nodeLinkTransfers: [],
    homeFolderBecomesDestination: false,
    postersAgain: false,
    pagesThroughTarget: false,
    relayHttpsPauses: false,
  },
  estimateSeconds: 60,
  bytes: 1.1e9,
  self: "home",
  target: "vps",
};

// home answers from its first process until the start, then from the Worker
// process after the change: the tab never reads the paused one between them.
function skipsThePause() {
  let started = false;
  return [
    http.get(`*/api/v1/nodes/${ids.vps}/handover/preview`, () => HttpResponse.json(ready)),
    http.post(`*/api/v1/nodes/${ids.vps}/handover`, () => {
      started = true;
      return HttpResponse.json({ id: "change-1" }, { status: 202 });
    }),
    http.get("*/api/v1/status", () =>
      HttpResponse.json({
        claim: "controller",
        passkeys: noPasskeys,
        startedAt: started ? "2026-11-01T09:05:00Z" : startedAt,
      }),
    ),
  ];
}

test("a change that ends before the tab reads home paused closes the dialog on the Node page", async () => {
  const { router } = renderApp({
    path: `/nodes/${ids.vps}`,
    handlers: [
      ...threeNodes,
      ...nodeSystems({ systems: { [ids.home]: homeSystem, [ids.vps]: homeSystem } }).handlers,
      ...skipsThePause(),
    ],
  });
  await userEvent.click(page.getByRole("button", { name: "Make this the Controller…" }));
  const dialog = page.getByRole("dialog", { name: "Make vps the Controller?" });
  await userEvent.click(dialog.getByRole("button", { name: "Make vps the Controller" }));

  await expect.element(dialog).not.toBeInTheDocument();
  expect(router.state.location.pathname).toBe(`/nodes/${ids.vps}`);
});
