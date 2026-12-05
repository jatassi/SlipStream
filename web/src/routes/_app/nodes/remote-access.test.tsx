import { HttpResponse, http } from "msw";
import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import type { ReachabilityCard, ReachabilityRoute } from "../../../api/gen/model";
import { joinCodeServer } from "../../../test/join-codes";
import { homeId } from "../../../test/nodes";
import {
  cards,
  connectBack,
  connectRefused,
  dnsA,
  forward,
  plexRoute,
  remoteAccessServer,
  uiRoute,
  wanted,
} from "../../../test/remote-access";
import { renderApp } from "../../../test/render-app";

function open(card: ReachabilityCard | null, routes?: ReachabilityRoute[]) {
  const shown = wanted(card);
  const server = remoteAccessServer(routes === undefined ? shown : { ...shown, routes });
  renderApp({
    path: "/nodes/remote-access",
    handlers: [...server.handlers, ...joinCodeServer().handlers],
  });
  return server;
}

const button = (name: string) => page.getByRole("button", { name, exact: true });

test.each([
  { card: cards.fail, chip: "Needs a relay", buttons: [] },
  { card: cards.warn, chip: "Fixable", buttons: ["Turn on Open router ports automatically"] },
])("a $chip card offers only its fix as a button", async ({ card, chip, buttons }) => {
  open(card);
  const callout = page.getByRole("status").filter({ hasText: card.subject });
  await expect.element(callout.getByText(chip, { exact: true })).toBeVisible();
  expect(
    callout
      .getByRole("button")
      .elements()
      .map((element) => element.textContent),
  ).toEqual(buttons);
});

test("the map-ports fix turns on Open router ports automatically for its Node", async () => {
  const server = open(cards.warn);
  await userEvent.click(button("Turn on Open router ports automatically"));
  await expect
    .poll(() => server.sent)
    .toContainEqual({
      what: `node ${homeId}`,
      body: { values: { "reachability.mapPorts": true } },
    });
});

test("a route nothing outside tested offers to add a Node and raises no signal", async () => {
  open(cards.untested);
  await userEvent.click(button("Add a Node"));
  await expect
    .element(page.getByRole("status").filter({ hasText: "Living room Plex" }))
    .not.toBeInTheDocument();
  await expect.element(page.getByRole("dialog", { name: "Add a Node" })).toBeVisible();
});

test.each([
  { hop: "DNS", check: dnsA, leads: dnsA.meaning, meaningShown: 1, disclosures: 1 },
  { hop: "Origin", check: connectRefused, leads: forward.step, meaningShown: 0, disclosures: 2 },
  { hop: "Origin", check: connectBack, leads: connectBack.found, meaningShown: 0, disclosures: 2 },
])(
  "the $hop hop's $check.id check says what passing means only when it passes, with one Details",
  async ({ hop, check, leads, meaningShown, disclosures }) => {
    open(cards.warn);
    await userEvent.click(
      page
        .getByRole("list", { name: "Hops of Living room Plex" })
        .getByRole("button", { name: new RegExp(`^${hop} `, "u") }),
    );
    await expect.element(page.getByText(leads, { exact: false })).toBeVisible();
    expect(page.getByText(check.meaning).elements()).toHaveLength(meaningShown);
    expect(
      page.getByRole("complementary").getByRole("button", { name: "Details" }).elements(),
    ).toHaveLength(disclosures);
  },
);

test("a failing route leaves its fix to the card and its hops, whether or not the card is its", async () => {
  const other: ReachabilityRoute = {
    ...plexRoute,
    exposure: {
      ...plexRoute.exposure,
      id: "0199f3c0-3333-7000-8000-000000000009",
      subject: "Den Plex",
    },
  };
  open(cards.warn, [plexRoute, other]);
  await expect.element(page.getByRole("region", { name: "Den Plex" })).toBeVisible();
  expect(page.getByText(forward.step, { exact: false }).elements()).toHaveLength(0);
});

test("a route that folds after its fix closes the Inspector on its hop", async () => {
  await page.viewport(1440, 900);
  const before = wanted(cards.warn);
  let shown = before;
  const server = remoteAccessServer(before);
  renderApp({
    path: "/nodes/remote-access",
    handlers: [
      http.get("*/api/v1/remote-access", () => HttpResponse.json(shown)),
      ...server.handlers,
      ...joinCodeServer().handlers,
    ],
  });
  await userEvent.click(
    page
      .getByRole("list", { name: "Hops of Living room Plex" })
      .getByRole("button", { name: /^Origin /u }),
  );
  await expect.element(page.getByRole("complementary")).toBeVisible();
  shown = {
    ...before,
    card: null,
    routes: [
      uiRoute,
      { ...plexRoute, verdict: "reachable", folded: true, card: "none", fix: null },
    ],
  };
  await userEvent.click(button("Turn on Open router ports automatically"));
  await expect
    .element(page.getByRole("list", { name: "Hops of Living room Plex" }))
    .not.toBeInTheDocument();
  await expect.element(page.getByRole("complementary")).not.toBeInTheDocument();
});

const relayedNote =
  "Living room Plex goes through the Relay Node, so IPv6 is enough doesn't apply.";

test("IPv6 is enough is disabled on a route through the Relay Node, saying why", async () => {
  open(cards.warn, [
    uiRoute,
    {
      ...plexRoute,
      exposure: { ...plexRoute.exposure, relayed: true },
      ipv6Enough: { on: false, relayed: true, relayedNote, cutOff: [] },
    },
  ]);
  await userEvent.click(button("Living room Plex actions"));
  const item = page.getByRole("menuitemcheckbox", { name: "IPv6 is enough" });
  await expect.element(item).toHaveAttribute("aria-disabled", "true");
  await expect.element(item).toHaveAccessibleDescription(relayedNote);
});

test("the Origin hop's IPv6 is enough switch turns on at once when nobody is cut off", async () => {
  await page.viewport(1440, 900);
  const offered: ReachabilityRoute = {
    ...plexRoute,
    ipv6Enough: { on: false, relayed: false, cutOff: [] },
    hops: [
      ...plexRoute.hops.slice(0, 2),
      {
        kind: "origin",
        worst: "fails",
        facts: [{ id: "ipv6-enough-offer", text: "IPv6 viewers can connect to home directly." }],
        checks: [connectRefused],
      },
      ...plexRoute.hops.slice(3),
    ],
  };
  const edits: unknown[] = [];
  const server = remoteAccessServer({ ...wanted(cards.warn), routes: [uiRoute, offered] });
  renderApp({
    path: "/nodes/remote-access",
    handlers: [
      http.patch("*/api/v1/remote-access/exposures/:id", async ({ request }) => {
        edits.push(await request.json());
        return HttpResponse.json({ ...offered.exposure, ipv6Enough: true });
      }),
      ...server.handlers,
      ...joinCodeServer().handlers,
    ],
  });
  await userEvent.click(
    page
      .getByRole("list", { name: "Hops of Living room Plex" })
      .getByRole("button", { name: /^Origin /u }),
  );
  await userEvent.click(page.getByRole("switch", { name: "IPv6 is enough" }));
  await expect.poll(() => edits).toEqual([{ ipv6Enough: true }]);
  expect(page.getByRole("dialog").elements()).toHaveLength(0);
});
