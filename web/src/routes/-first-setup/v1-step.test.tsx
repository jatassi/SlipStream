import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import type { IntakeRootMatching } from "../../api/gen/model";
import { getGetAddressMockHandler } from "../../api/gen/query/identity/identity.msw";
import { addServer } from "../../test/adding";
import { done, firstSetup, todo } from "../../test/first-setup";
import { serveFolders, unixFolder } from "../../test/folders";
import { intakeServer, readyRun, v1Run } from "../../test/intake";
import { nodesAre } from "../../test/nodes";
import { renderApp } from "../../test/render-app";
// oxlint-disable-next-line import/max-dependencies -- the step walks every face against one server
import { media } from "../../test/roots";

const tib = 1024 ** 4;

function open(intake: Parameters<typeof intakeServer>[0] = {}) {
  const setup = firstSetup([done("remote-access"), todo("slipstream-v1")]);
  const server = intakeServer(intake);
  renderApp({
    path: "/setup/slipstream-v1",
    handlers: [
      ...setup.handlers,
      ...server.handlers,
      ...addServer().handlers,
      nodesAre(media),
      getGetAddressMockHandler({
        address: "https://slipstream.example.test",
        suggestedAddress: "",
      }),
    ],
  });
  return server;
}

test("Choose another file picks any .db file through the browser", async () => {
  serveFolders({
    [media.id]: {
      places: [{ name: "/", path: "/", kind: "local", free: tib, total: 4 * tib }],
      folders: {
        "/": unixFolder("/", ["srv"]),
        "/srv": unixFolder("/srv", [], ["slipstream.db"]),
      },
    },
  });
  const server = open();
  await userEvent.click(page.getByRole("button", { name: "Choose another file" }));
  await userEvent.click(page.getByRole("option", { name: /^\/ /u }));
  await userEvent.click(page.getByRole("option", { name: "srv", exact: true }));
  await userEvent.click(page.getByRole("option", { name: "slipstream.db" }));
  await expect
    .poll(() => server.sent)
    .toEqual([
      {
        what: "create",
        body: {
          source: "slipstream-v1",
          node: media.id,
          path: "/srv/slipstream.db",
        },
      },
    ]);
});

test("Fetching says how many records are looked up and which source isn't responding", async () => {
  open({
    run: v1Run("fetching", {
      progress: { done: 1200, total: 3400 },
      notResponding: "TMDB",
    }),
  });
  await expect.element(page.getByText("Looking up your films… 1,200 of 3,400")).toBeVisible();
  await expect
    .element(page.getByText("TMDB isn't responding. SlipStream retries automatically."))
    .toBeVisible();
});

test("bringing in counts each kind as it comes over", async () => {
  open({
    run: v1Run("bringing-in", {
      counts: [{ kind: "work:cinema", outcome: "bring", n: 1204 }],
      kinds: [
        { kind: "account", done: 2, total: 2 },
        { kind: "work:cinema", done: 300, total: 1204 },
      ],
    }),
  });
  await expect.element(page.getByText("Bringing in 2 of 2 people")).toBeVisible();
  await expect.element(page.getByText("Bringing in 300 of 1,204 films")).toBeVisible();
});

const matching: IntakeRootMatching[] = [
  {
    root: "0199f0a1-4444-7000-8000-000000000001",
    label: "Films library root on media",
    path: "/data/films",
    contentType: "cinema",
    works: 1204,
    matched: 1200,
    compared: true,
  },
  {
    root: "0199f0a1-4444-7000-8000-000000000002",
    label: "Films library root at /data/more on den",
    path: "/data/more",
    contentType: "cinema",
    works: 10,
    matched: 0,
    compared: false,
    waiting: "den",
  },
];

test("the report counts each root's matched files, those without any lead to Wanted, and it has no Skip", async () => {
  open({ run: { ...readyRun, state: "brought-in", roots: matching } });
  await expect
    .element(
      page.getByRole("listitem").filter({
        hasText: "Films library root on media: 1,200 of 1,204 films matched. 4 have no files.",
      }),
    )
    .toBeVisible();
  await expect.element(page.getByRole("link", { name: "4 have no files" })).toBeVisible();
  await expect
    .element(page.getByText("Films library root at /data/more on den: 0 of 10 films matched"))
    .toBeVisible();
  await expect.element(page.getByText("Waiting for den")).toBeVisible();
  expect(page.getByRole("button", { name: "Skip" }).query()).toBeNull();
});
