import { HttpResponse, type RequestHandler, http } from "msw";
import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import type { IntakeRootMatching } from "../../api/gen/model";
import { getGetAddressMockHandler } from "../../api/gen/query/identity/identity.msw";
import { addServer } from "../../test/adding";
import { done, firstSetup, stepHeading, todo } from "../../test/first-setup";
import { serveFolders, unixFolder } from "../../test/folders";
import { problem } from "../../test/handlers";
import { intakeServer, readyRun, v1Path, v1Run } from "../../test/intake";
// oxlint-disable-next-line import/max-dependencies -- the step walks every face against one server
import { nodesAre } from "../../test/nodes";
import { renderApp } from "../../test/render-app";
import { media } from "../../test/roots";

const tib = 1024 ** 4;

function open(intake: Parameters<typeof intakeServer>[0] = {}, more: RequestHandler[] = []) {
  const setup = firstSetup([done("remote-access"), todo("slipstream-v1")]);
  const server = intakeServer(intake);
  renderApp({
    path: "/setup/slipstream-v1",
    handlers: [
      ...more,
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
  return { setup, server };
}

test("Choose offers the file found on each Node, and any other .db file through the browser", async () => {
  serveFolders({
    [media.id]: {
      places: [{ name: "/", path: "/", kind: "local", free: tib, total: 4 * tib }],
      folders: {
        "/": unixFolder("/", ["srv"]),
        "/srv": unixFolder("/srv", [], ["slipstream.db"]),
      },
    },
  });
  const { server } = open();
  await expect.element(stepHeading("Bring in SlipStream v1")).toBeVisible();
  await expect.element(page.getByText(`Found on ${media.name}:`)).toBeVisible();
  await expect.element(page.getByText(v1Path)).toBeVisible();
  await userEvent.click(page.getByRole("button", { name: "Use this file" }));
  await userEvent.click(page.getByRole("button", { name: "Choose another file" }));
  await userEvent.click(page.getByRole("option", { name: /^\/ /u }));
  await userEvent.click(page.getByRole("option", { name: "srv", exact: true }));
  await userEvent.click(page.getByRole("option", { name: "slipstream.db" }));
  await expect
    .poll(() => server.sent)
    .toEqual([
      {
        what: "create",
        body: { source: "slipstream-v1", node: media.id, path: v1Path },
      },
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

test("Fetching says how many records are looked up", async () => {
  open({ run: v1Run("fetching", { progress: { done: 1200, total: 3400 } }) });
  await expect.element(page.getByText("Looking up your films… 1,200 of 3,400")).toBeVisible();
});

test("the preview leads with what comes over, names each person's email once, and a refused email shows under its field", async () => {
  const { server } = open({ run: readyRun, refuseEmail: 3 });
  await expect
    .element(
      page.getByText(
        "SlipStream will bring in 1,204 films, 3 people, 12 Requests and 2 notification connections. 3 films, 4 settings and 1 indexer stay behind. Details lists why.",
      ),
    )
    .toBeVisible();
  await expect.element(page.getByText("/data/films, 1,204 films.")).toBeVisible();
  const people = page.getByRole("table", { name: "People" });
  await expect.element(people.getByText("ada@example.test")).toBeVisible();
  expect(people.getByText("This is you").elements()).toHaveLength(1);
  const shown = people
    .getByText(/^Email for /u)
    .elements()
    .filter((label) => label.getBoundingClientRect().width > 1);
  expect(shown).toHaveLength(0);
  const email = page.getByRole("textbox", { name: "Email for theo" });
  await userEvent.fill(email, "ada@example.test");
  await userEvent.click(page.getByRole("button", { name: "Bring in" }));
  await expect.element(email).toHaveAccessibleDescription(/You use ada@example.test/u);
  expect(server.sent).toContainEqual({
    what: "patch",
    body: { people: [{ id: 3, email: "ada@example.test" }] },
  });
  expect(server.sent).toContainEqual({ what: "start" });
});

test("bringing in counts each kind as it comes over, and Skip is refused with why", async () => {
  open(
    {
      run: v1Run("bringing-in", {
        counts: [{ kind: "work:cinema", outcome: "bring", n: 1204 }],
        kinds: [
          { kind: "account", done: 2, total: 2 },
          { kind: "work:cinema", done: 300, total: 1204 },
        ],
      }),
    },
    [
      http.put("*/api/v1/first-run/steps/:id", () =>
        problem(
          409,
          "bringing_in",
          "SlipStream is bringing in SlipStream v1. Finish setup once it's done.",
        ),
      ),
    ],
  );
  await expect.element(page.getByText("Bringing in 2 of 2 people")).toBeVisible();
  await expect.element(page.getByText("Bringing in 300 of 1,204 films")).toBeVisible();
  await expect.element(page.getByText("You can leave this page.")).toBeVisible();
  await userEvent.click(page.getByRole("button", { name: "Skip" }));
  await expect
    .element(page.getByRole("alert"))
    .toHaveTextContent("SlipStream is bringing in SlipStream v1. Finish setup once it's done.");
});

const link = {
  account: "0199f0a1-3333-7000-8000-000000000002",
  name: "maya",
  email: "maya@example.com",
  url: "https://slipstream.example.test/reset#t=1",
  expiresAt: new Date().toISOString(),
};

const issuing = http.post("*/api/v1/intake/runs/:id/reset-links", () =>
  HttpResponse.json({
    batch: link.account,
    mail: false,
    lifetime: 86_400,
    links: [link],
  }),
);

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

test("the report counts each root's matched files, and those without any lead to Wanted", async () => {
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
});

test("the report says what came over, lists the Reset links it issued, and only Continue leaves it", async () => {
  const { setup } = open(
    {
      run: {
        ...readyRun,
        state: "brought-in",
        roots: matching,
      },
    },
    [issuing],
  );
  await expect
    .element(
      page.getByText(
        "Brought in 1,204 films, 3 people, 12 Requests and 2 notification connections.",
      ),
    )
    .toBeVisible();
  await userEvent.click(page.getByRole("button", { name: "Send Reset links" }));
  await expect
    .element(page.getByRole("textbox", { name: "maya (maya@example.com)" }))
    .toHaveAccessibleDescription("Not sent. Copy the link.");
  await expect.element(page.getByRole("button", { name: "Download the list" })).toBeVisible();
  await expect
    .element(page.getByText("Turn on automatic search when SlipStream v1 is stopped."))
    .toBeVisible();
  expect(page.getByRole("button", { name: "Skip" }).query()).toBeNull();
  await userEvent.click(page.getByRole("button", { name: "Continue" }));
  await expect.poll(() => setup.writes).toEqual([{ id: "slipstream-v1", outcome: "done" }]);
});
