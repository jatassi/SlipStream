import { expect, test } from "vitest";
import { page } from "vitest/browser";

import type {
  FilesCellList,
  FilesNeed,
  FilesWaitingNeedCode,
  GrabsGrab,
} from "../../api/gen/model";
import { getGetWorkCellsMockHandler } from "../../api/gen/query/files/files.msw";
import { getListGrabsMockHandler } from "../../api/gen/query/grabs/grabs.msw";
import { orchardId } from "../../test/library";
import { homeId, seedboxId } from "../../test/nodes";
import { renderApp } from "../../test/render-app";
import { awayGrab as stuck, upgradable } from "../../test/work-cells";
import { workServer } from "../../test/work-server";

function openWith(needsYou: FilesNeed[], grabs: GrabsGrab[] = []) {
  const cells: FilesCellList = { ...upgradable, needsYou };
  renderApp({
    path: `/works/${orchardId}`,
    handlers: [
      getGetWorkCellsMockHandler(cells),
      getListGrabsMockHandler({ grabs }),
      ...workServer().handlers,
    ],
  });
  return page.getByRole("region", { name: "Needs you" });
}

const transmission = {
  id: "7d3f9b1e-5a2c-4e8f-b6d0-1c3e5a7f9b2d",
  kind: "transmission",
  name: "Transmission",
} as const;
const qbittorrent = {
  id: "2b4d6f8a-0c1e-4a3b-9d5f-7e9a1c3b5d7f",
  kind: "qbittorrent",
  name: "qBittorrent",
} as const;
const fetching = { stage: "fetching", torrentId: null } as const;

const waits: readonly {
  grab: GrabsGrab;
  code: FilesWaitingNeedCode;
  subject: string;
  fact: string;
  action: string;
}[] = [
  {
    grab: { ...stuck, id: "a0000000-0000-4000-8000-000000000001" },
    code: "node_away",
    subject: "Waiting for seedbox",
    fact: "once seedbox is back online",
    action: "Open seedbox",
  },
  {
    grab: { ...stuck, id: "a0000000-0000-4000-8000-000000000002", downloadClient: transmission },
    code: "client_away",
    subject: "Waiting for Transmission on seedbox",
    fact: "once Transmission responds",
    action: "Send to another client",
  },
  {
    grab: {
      ...stuck,
      ...fetching,
      id: "a0000000-0000-4000-8000-000000000003",
      waitsFor: { nodeId: stuck.nodeId, client: qbittorrent, off: false },
    },
    code: "node_away",
    subject: "Waiting to send to qBittorrent on seedbox",
    fact: "seedbox is offline",
    action: "Send to another client",
  },
  {
    grab: {
      ...stuck,
      ...fetching,
      id: "a0000000-0000-4000-8000-000000000004",
      nodeId: homeId,
      waitsFor: { nodeId: seedboxId, client: null, off: false },
    },
    code: "node_away",
    subject: "Waiting to send to the built-in client on seedbox",
    fact: "seedbox is offline",
    action: "Send to another client",
  },
  {
    grab: {
      ...stuck,
      ...fetching,
      id: "a0000000-0000-4000-8000-000000000005",
      nodeId: homeId,
      source: "manual",
      waitsFor: { nodeId: seedboxId, client: qbittorrent, off: true },
    },
    code: "client_off",
    subject: "Waiting for qBittorrent on seedbox",
    fact: "qBittorrent on seedbox is off or deleted, or seedbox doesn't have the Downloading Role",
    action: "Send to another client",
  },
  {
    grab: {
      ...stuck,
      ...fetching,
      id: "a0000000-0000-4000-8000-000000000006",
      nodeId: homeId,
      source: "manual",
      waitsFor: { nodeId: seedboxId, client: null, off: true },
    },
    code: "client_off",
    subject: "Waiting for the built-in client on seedbox",
    fact: "seedbox doesn't have the Downloading Role",
    action: "Send to another client",
  },
];

test("each wait names what it waits for and how to end it, beside the upgrades and a missing library root", async () => {
  const needsYou = openWith(
    [
      {
        kind: "upgrade",
        itemIds: [upgradable.items[0]?.itemId ?? ""],
        edition: "any",
        upgrades: [upgradable.cells[0]?.targetId ?? ""],
      },
      ...waits.map(({ grab, code }) => ({
        kind: "waiting" as const,
        grabId: grab.id,
        code,
        clientError: null,
        importWait: null,
      })),
      { kind: "no_root" },
    ],
    waits.map(({ grab }) => grab),
  );
  const upgrades = needsYou.getByRole("list", { name: "Upgrades available" });
  await expect.element(upgrades).toMatchTextContent(/^Upgrade available for 1080p.+Search/u);
  await expect.element(needsYou.getByText("This film has no library root")).toBeVisible();
  await expect.element(needsYou.getByRole("button", { name: "Open Library roots" })).toBeVisible();
  await expect.element(needsYou.getByRole("button", { name: "Open seedbox" })).toBeVisible();
  for (const { subject, fact, action } of waits) {
    const wait = needsYou.getByRole("status").filter({ hasText: subject });
    expect(wait.element().textContent).toContain(fact);
    expect(wait.getByRole("button", { name: action }).elements()).toHaveLength(1);
  }
});

test("nothing needing the Admin shows no Needs you", async () => {
  openWith([]);
  await expect.element(page.getByRole("table", { name: "Editions and Targets" })).toBeVisible();
  await expect.element(page.getByRole("region", { name: "Needs you" })).not.toBeInTheDocument();
});
