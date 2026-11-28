import { expect, onTestFinished, test } from "vitest";
import { commands, page, userEvent } from "vitest/browser";

import type { NodesGesture } from "../../../api/gen/model";
import { fixtureOf } from "../../../diagram/fixtures";
import { takeTraffic } from "../../../live/traffic";
import { ids, vps } from "../../../test/landing";
import { home, nodesAre, seedbox, topologyIs, topologyOf } from "../../../test/nodes";
import { renderApp } from "../../../test/render-app";
import { board, boardIs, homeSeat, outcome, rolesServer, seedboxSeat } from "../../../test/roles";
import { copying, transfersApi } from "../../../test/transfers";

const diagram = () => page.getByRole("figure", { name: "Diagram" });
const review = () => page.getByRole("dialog", { name: "Review the change" });
const chip = (node: string, role: string) => `[data-node="${node}"] [data-chip="${role}"]`;
const tile = (node: string) => `[data-node="${node}"] [data-item="tile.base"]`;

const gestures: NodesGesture[] = [
  { role: "downloading", from: ids.home, to: ids.vps, verdict: "allow", word: "Moves" },
  { role: "downloading", to: ids.vps, verdict: "allow", word: "Adds" },
  {
    role: "downloading",
    from: ids.home,
    to: ids.seedbox,
    verdict: "block",
    word: "seedbox is offline",
  },
];

const vpsSeat = { ...seedboxSeat, id: ids.vps, name: "vps", assigned: [], roles: [] };

function dragServer() {
  const server = rolesServer({ plans: [outcome({})], sets: [] });
  const handlers = [
    nodesAre(home, seedbox, vps),
    topologyIs(topologyOf([home, seedbox, vps], { rtt: 24 })),
    boardIs({ ...board(homeSeat, seedboxSeat, vpsSeat), gestures }),
    ...server.handlers,
  ];
  return { ...server, handlers };
}

const visible = (selector: string): number =>
  [...document.querySelectorAll(selector)].filter(
    (element) => Number(element.getAttribute("opacity")) > 0,
  ).length;

const textsOf = (selector: string): string[] =>
  [...document.querySelectorAll(selector)]
    .map((element) => element.textContent.trim())
    .filter((text) => text !== "");

test("a drop the plan blocks opens nothing", async () => {
  const server = dragServer();
  renderApp({ path: "/nodes", handlers: server.handlers });
  await expect.element(diagram()).toBeVisible();
  await commands.drag(chip(ids.home, "downloading"), tile(ids.seedbox));
  await commands.drag(chip(ids.home, "downloading"), chip(ids.home, "searching"));
  expect(review().query()).toBeNull();
  expect(server.planned).toEqual([]);
});

test("the Roster says everything the Diagram draws, from the same Nodes", async () => {
  const { topology, board: shown } = fixtureOf(8);
  renderApp({ path: "/nodes", handlers: [nodesAre(), topologyIs(topology), boardIs(shown)] });
  await expect.element(diagram()).toBeVisible();
  const drawn = textsOf(".diagram svg text:not([data-open-sign] text)").map((text) =>
    text.toLowerCase(),
  );
  expect(drawn.length).toBeGreaterThan(topology.nodes.length);
  await userEvent.click(
    page.getByRole("navigation", { name: "View" }).getByRole("link", { name: "List" }),
  );
  const roster = page.getByRole("list", { name: "Nodes list" });
  await expect.element(roster).toBeVisible();
  const said = roster.element().textContent.toLowerCase();
  expect(drawn.filter((text) => !said.includes(text))).toEqual([]);
});

test("under reduced motion the Diagram is one still frame: capsules spaced along the links, boards at their fill", async () => {
  await commands.emulateReducedMotion(true);
  onTestFinished(() => commands.emulateReducedMotion(false));
  const { topology, board: shown, traffic } = fixtureOf(5);
  takeTraffic(traffic[0]);
  takeTraffic(traffic[1]);
  renderApp({ path: "/nodes", handlers: [nodesAre(), topologyIs(topology), boardIs(shown)] });
  await expect.element(diagram()).toBeVisible();
  await expect.poll(() => visible(".diagram .cell")).toBeGreaterThan(0);
  expect(visible(".diagram [data-capsules] > *")).toBeGreaterThan(0);
  const frame = document.querySelector(".diagram svg")?.innerHTML;
  await new Promise<void>((resolve) => {
    setTimeout(resolve, 300);
  });
  expect(document.querySelector(".diagram svg")?.innerHTML).toBe(frame);
});

test("dragging with Alt held adds the Role to the other Node and keeps it where it was, though text is selected in the Diagram", async () => {
  const server = dragServer();
  renderApp({ path: "/nodes", handlers: server.handlers });
  await expect.element(diagram()).toBeVisible();
  document.getSelection()?.selectAllChildren(diagram().element());
  await userEvent.keyboard("{Alt>}");
  await commands.drag(chip(ids.home, "downloading"), tile(ids.vps));
  await userEvent.keyboard("{/Alt}");
  await expect.element(review()).toBeVisible();
  await expect.poll(() => server.planned).toHaveLength(1);
  expect(
    server.planned[0]?.set.map(({ nodeId, roles }) => [nodeId, roles.includes("downloading")]),
  ).toEqual([[ids.vps, true]]);
});

test("a television's screen is lit while its Node is online and a Media Server it reaches responds", async () => {
  const { topology, board: shown } = fixtureOf(6);
  renderApp({ path: "/nodes", handlers: [nodesAre(), topologyIs(topology), boardIs(shown)] });
  await expect.element(diagram()).toBeVisible();
  const screen = (name: string) => {
    const node = topology.nodes.find((candidate) => candidate.name === name);
    const element = document.querySelector<SVGElement>(
      `[data-node="${node?.id ?? ""}"] [data-screen]`,
    );
    if (element === null) {
      throw new Error(`${name} draws no television`);
    }
    return element.dataset["screen"] === "lit";
  };
  expect([screen("home"), screen("seedbox"), screen("office")]).toEqual([true, true, false]);
});

const vpsTraffic = (at: string) => ({
  at,
  links: [{ a: ids.home, b: ids.vps, abBps: 250_000, baBps: 6_000_000, rttMs: 24 }],
  nodes: [],
});

const moving = {
  ...copying,
  purpose: "move" as const,
  jobName: "The Quiet Orchard (2021)",
  source: { nodeId: ids.vps, nodeName: "vps" },
  destination: { ...copying.destination, nodeId: ids.home, nodeName: "home" },
};
const notifying = {
  ...home,
  roles: [...home.roles, { role: "notifying", state: "holding" } as const],
};

const press = (selector: string) =>
  userEvent.click(page.elementLocator(document.querySelector(selector) ?? document.body));

async function expectLinkInspectorFromAMiss() {
  const conduit = document.querySelector(`[data-link="${ids.vps}"] path`);
  const away = { bubbles: true, clientX: 0, clientY: 0, pointerId: 1, button: 0 };
  for (const type of ["pointerdown", "pointerup", "click"]) {
    conduit?.dispatchEvent(new PointerEvent(type, away));
  }
  const link = page.getByRole("complementary", { name: "home and vps" });
  await expect
    .element(link)
    .toMatchTextContent(
      "vps sends home 48.0 Mbit/s and receives 2.0 Mbit/s. This includes the link and every Transfer between them.",
    );
  await expect.element(link.getByRole("heading", { name: "Moving on this link" })).toBeVisible();
  await expect
    .element(link.getByRole("listitem"))
    .toHaveTextContent("The Quiet Orchard (2021), from vps to home");
}

test("a click opens the Inspector for what it pressed: a Node's tile, a Role chip a press would start dragging, or a link whose thin conduit the click's point misses, which lists the Moves crossing it", async () => {
  takeTraffic(vpsTraffic("2026-10-26T14:00:00Z"));
  takeTraffic(vpsTraffic("2026-10-26T14:00:01Z"));
  renderApp({
    path: "/nodes",
    handlers: [
      nodesAre(notifying, seedbox, vps),
      topologyIs(topologyOf([notifying, seedbox, vps], { rtt: 24 })),
      ...dragServer().handlers,
      ...transfersApi({ transfers: [moving, copying] }).handlers,
    ],
  });
  await expect.element(diagram()).toBeVisible();

  await press(tile(ids.vps));
  const node = page.getByRole("complementary", { name: "vps" });
  await expect.element(node).toBeVisible();
  await userEvent.keyboard("{Escape}");
  await expect.element(node).not.toBeInTheDocument();

  await press(chip(ids.home, "downloading"));
  const role = page.getByRole("complementary", { name: "Downloading on home" });
  await expect.element(role.getByText("home's Roles are set in its Roles section.")).toBeVisible();
  await expect
    .element(role.getByRole("link", { name: "Torrent client" }))
    .toHaveAttribute("href", `/nodes/${ids.home}/torrent-client`);
  await userEvent.keyboard("{Escape}");
  await expect.element(role).not.toBeInTheDocument();

  await press(chip(ids.home, "notifying"));
  const notifier = page.getByRole("complementary", { name: "Notifying on home" });
  await expect.element(notifier.getByText("home has the Notifying Role.")).toBeVisible();
  await expect
    .element(
      notifier.getByText(
        "A Node with this Role receives your notification connections' secrets to send messages.",
      ),
    )
    .toBeVisible();
  await userEvent.keyboard("{Escape}");
  await expect.element(notifier).not.toBeInTheDocument();

  await expectLinkInspectorFromAMiss();
});
