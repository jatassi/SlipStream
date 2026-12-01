import { HttpResponse, http } from "msw";
import { expect, test } from "vitest";
import { type Locator, page, userEvent } from "vitest/browser";

import { getGetSystemMockHandler } from "../../api/gen/query/system/system.msw";
import {
  getListContentTypesMockHandler,
  getListLibraryMockHandler,
} from "../../api/gen/query/works/works.msw";
import { dialogGone } from "../../test/dialogs";
import { cinema, orchardId, orchardRow } from "../../test/library";

import { asPhone } from "../../test/viewport";
import { renderApp } from "../../test/render-app";
import { workServer } from "../../test/work-server";

const mainNav = () => page.getByRole("navigation", { name: "Main" });
const tabs = () => page.getByRole("navigation", { name: "Tabs" });
const texts = (items: Locator) => items.all().map((item) => item.element().textContent);

const moreButtons = [
  "Films",
  "Requests3",
  "Nodes needs attention",
  "Health",
  "Accounts",
  "Settings",
  "Tasks",
  "Your Account",
  "Open the portal",
  "Restart SlipStream…",
  "Sign out",
  "Cancel",
];

const system = getGetSystemMockHandler({
  build: { stamped: true, version: "0.4.0" },
  dataDir: "/data/home",
  logsDir: "/data/home/logs",
  http: { configured: "127.0.0.2:8080" },
  listeners: {
    http: "127.0.0.2:8080",
    torrent: "127.0.0.2:6881",
    link: "127.0.0.2:8485",
    control: "/data/home/control.sock",
  },
  pid: 4242,
  seed: "home",
  startedAt: "2026-10-12T09:00:00Z",
});

test("the phone shell has a tab bar with the Activity count as a badge, and More lists the rest of the nav with the Requests count, the Nodes alert's dot and the version", async () => {
  await asPhone();
  renderApp({
    path: "/library",
    handlers: [
      getListContentTypesMockHandler({ contentTypes: [cinema] }),
      system,
      http.get("*/api/v1/counts", () =>
        HttpResponse.json({
          activity: 2,
          pendingRequests: 3,
          downloads: { done: 0, wanted: 0, allPaused: false },
          alerts: { nodes: "warn" },
        }),
      ),
    ],
  });
  await expect
    .poll(() => texts(tabs().getByRole("listitem")))
    .toEqual(["Home", "Library", "Activity2", "Search", "More"]);
  await expect
    .element(tabs().getByRole("link", { name: "Library" }))
    .toHaveAttribute("aria-current", "page");
  await expect.element(mainNav()).not.toBeInTheDocument();
  await expect.element(page.getByRole("heading", { name: "Library", level: 1 })).toBeVisible();

  await userEvent.click(tabs().getByRole("button", { name: "More" }));
  const sheet = page.getByRole("dialog", { name: "More" });
  await expect.element(sheet.getByText("SlipStream 0.4.0")).toBeVisible();
  await expect
    .element(sheet.getByRole("button", { name: /^Nodes/u }))
    .toHaveTextContent("Nodes needs attention");
  expect(texts(sheet.getByRole("button").filter({ hasText: /./u }))).toEqual(moreButtons);
  const startup = sheet.getByRole("switch", { name: "Startup animation" });
  await expect.element(startup).toBeChecked();
  await userEvent.click(sheet.getByText("Startup animation"));
  await expect.element(startup).not.toBeChecked();
  await expect.element(sheet).toBeVisible();
  await userEvent.click(sheet.getByRole("button", { name: /^Nodes/u }));
  await expect.element(sheet).not.toBeInTheDocument();
  await expect
    .element(tabs().getByRole("button", { name: "More" }))
    .not.toHaveAttribute("aria-current");
});

test("on a phone Add lists each Content Type, and More reaches each Content Type's library under the Library tab and the portal", async () => {
  await asPhone();
  const { router } = renderApp({
    path: "/library",
    handlers: [getListContentTypesMockHandler({ contentTypes: [cinema] })],
  });
  await userEvent.click(page.getByRole("button", { name: "Add" }));
  const actions = page.getByRole("menu", { name: "Add a Work" });
  await expect.element(actions.getByRole("menuitem", { name: "Add a film" })).toBeVisible();
  await userEvent.keyboard("{Escape}");
  await expect.element(actions).not.toBeInTheDocument();

  const more = page.getByRole("dialog", { name: "More" });
  await userEvent.click(tabs().getByRole("button", { name: "More" }));
  await userEvent.click(more.getByRole("button", { name: "Films" }));
  await expect.poll(() => router.state.location.href).toBe("/library/cinema");
  await expect.element(page.getByRole("heading", { name: "Films", level: 1 })).toBeVisible();
  await expect
    .element(tabs().getByRole("link", { name: "Library" }))
    .toHaveAttribute("aria-current", "true");
  await dialogGone(more);

  await userEvent.click(tabs().getByRole("button", { name: "More" }));
  await userEvent.click(more.getByRole("button", { name: "Open the portal" }));
  await expect.poll(() => router.state.location.href).toBe("/portal");
  await expect.element(page.getByRole("heading", { name: "Home", level: 1 })).toBeVisible();
});

test("a pushed page goes back to its library, and a tab returns to where it was", async () => {
  await asPhone();
  const server = workServer();
  const { router } = renderApp({
    path: "/library/cinema",
    handlers: [getListLibraryMockHandler({ rows: [orchardRow] }), ...server.handlers],
  });
  await userEvent.click(page.getByRole("link", { name: "The Quiet Orchard" }));
  const back = page.getByRole("banner").getByRole("link", { name: "Films" });
  await expect.element(back).toHaveAttribute("href", "/library/cinema");
  await expect.element(page.getByRole("heading", { name: "The Quiet Orchard" })).toBeVisible();

  await userEvent.click(tabs().getByRole("link", { name: "Activity" }));
  await expect.poll(() => router.state.location.href).toBe("/activity");
  await userEvent.click(tabs().getByRole("link", { name: "Library" }));
  await expect.poll(() => router.state.location.href).toBe(`/works/${orchardId}`);

  await userEvent.click(back);
  await expect.poll(() => router.state.location.href).toBe("/library/cinema");
});
