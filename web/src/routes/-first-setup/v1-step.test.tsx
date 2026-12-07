import { type RequestHandler, http } from "msw";
import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import { getGetAddressMockHandler } from "../../api/gen/query/identity/identity.msw";
import { addServer } from "../../test/adding";
import { done, firstSetup, stepHeading, todo } from "../../test/first-setup";
import { serveFolders, unixFolder } from "../../test/folders";
import { problem } from "../../test/handlers";
import { intakeServer, readyRun, v1Path, v1Run } from "../../test/intake";
import { nodesAre } from "../../test/nodes";
// oxlint-disable-next-line import/max-dependencies -- the step walks every face against one server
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
  await expect.element(page.getByText(`Found on ${media.name}: ${v1Path}`)).toBeVisible();
  await userEvent.click(page.getByRole("button", { name: "Use this file" }));
  await userEvent.click(page.getByRole("button", { name: "Choose another file" }));
  await userEvent.click(page.getByRole("option", { name: /^\/ /u }));
  await userEvent.click(page.getByRole("option", { name: "srv", exact: true }));
  await userEvent.click(page.getByRole("option", { name: "slipstream.db" }));
  await expect
    .poll(() => server.sent)
    .toEqual([
      { what: "create", body: { source: "slipstream-v1", node: media.id, path: v1Path } },
      {
        what: "create",
        body: { source: "slipstream-v1", node: media.id, path: "/srv/slipstream.db" },
      },
    ]);
});

test("Fetching says how many records are looked up", async () => {
  open({ run: v1Run("fetching", { progress: { done: 1200, total: 3400 } }) });
  await expect.element(page.getByText("Looking up your films… 1,200 of 3,400")).toBeVisible();
});

test("the preview leads with what comes over, and a refused email shows under its field", async () => {
  const { server } = open({ run: readyRun, refuseEmail: 3 });
  await expect
    .element(
      page.getByText(
        "SlipStream will bring in 1,204 films, 3 people, 12 Requests and 2 notification connections. 3 films, 4 settings and 1 indexer stay behind. Details lists why.",
      ),
    )
    .toBeVisible();
  await expect.element(page.getByText("/data/films, 1,204 films.")).toBeVisible();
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

test("bringing in counts each kind, and Skip is refused with why", async () => {
  open(
    { run: v1Run("bringing-in", { counts: [{ kind: "work:cinema", outcome: "bring", n: 1204 }] }) },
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
  await expect.element(page.getByText("Bringing in 1,204 films")).toBeVisible();
  await expect.element(page.getByText("You can leave this page.")).toBeVisible();
  await userEvent.click(page.getByRole("button", { name: "Skip" }));
  await expect
    .element(page.getByRole("alert"))
    .toHaveTextContent("SlipStream is bringing in SlipStream v1. Finish setup once it's done.");
});

test("the report says what came over and only Continue leaves it", async () => {
  const { setup } = open({ run: { ...readyRun, state: "brought-in" } });
  await expect
    .element(
      page.getByText(
        "Brought in 1,204 films, 3 people, 12 Requests and 2 notification connections.",
      ),
    )
    .toBeVisible();
  await expect.element(page.getByRole("button", { name: "Send Reset links" })).toBeVisible();
  await expect
    .element(page.getByText("Turn on automatic search when SlipStream v1 is stopped"))
    .toBeVisible();
  expect(page.getByRole("button", { name: "Skip" }).query()).toBeNull();
  await userEvent.click(page.getByRole("button", { name: "Continue" }));
  await expect.poll(() => setup.writes).toEqual([{ id: "slipstream-v1", outcome: "done" }]);
});
