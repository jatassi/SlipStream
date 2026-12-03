import { HttpResponse, http } from "msw";
import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import type { ServingWorker } from "../api/gen/model";
import { getGetServingMockHandler } from "../api/gen/query/serving/serving.msw";
import { getGetStatusMockHandler } from "../api/gen/query/system/system.msw";
import { noPasskeys, problem, signedOut, startedAt } from "../test/handlers";
import { renderApp } from "../test/render-app";
import { worker } from "../test/worker";

const seedbox: ServingWorker = {
  name: "seedbox",
  controller: "home",
  fingerprint: "7Q2M-0K4D-91XB-3FHA",
  holding: ["Searching", "Downloading"],
  seeding: 3,
};

const workerNode = [
  getGetStatusMockHandler({ claim: "worker", passkeys: noPasskeys, startedAt }),
  getGetServingMockHandler(seedbox),
  http.get("*/api/v1/session", () =>
    problem(409, "worker_node", "This Node is a Worker. Manage it from its Controller."),
  ),
];

const unreachable = () => problem(503, "controller_unreachable", "The Controller can't be reached");

test.each(["/", "/sign-in", "/setup"])(
  "a visit to %s on a Worker lands on /worker",
  async (path) => {
    const { router } = renderApp({ path, handlers: workerNode });
    await expect
      .element(
        page.getByRole("heading", {
          name: "This Node is a Worker. Manage it from its Controller.",
        }),
      )
      .toBeVisible();
    expect(router.state.location.href).toBe("/worker");
    expect(document.querySelector("main")?.textContent).toBe(
      "This Node is a Worker. Manage it from its Controller.NameseedboxControllerhomeKey7Q2M-0K4D-91XB-3FHA",
    );
  },
);

test.each(["/", "/sign-in", "/worker"])(
  "a visit to %s at a Serving Worker that can't reach its Controller lands on its status card",
  async (path) => {
    const since = new Date(Date.now() - 60_000).toISOString();
    const { router } = renderApp({
      path,
      handlers: [
        getGetServingMockHandler({ ...seedbox, since }),
        http.get("*/api/v1/session", unreachable),
        http.get("*/api/v1/status", unreachable),
      ],
    });
    await expect
      .element(
        page.getByRole("heading", {
          name: /^seedbox hasn't been able to reach home since .+[^.]$/u,
        }),
      )
      .toBeVisible();
    expect(router.state.location.href).toBe("/serving");
    await expect
      .element(page.getByText("seedbox keeps seeding and finishes what it started."))
      .toBeVisible();
    await expect
      .element(page.getByText("Roles: Searching and Downloading · seeding 3 torrents."))
      .toBeVisible();
  },
);

test("the status card counts one torrent and names no Role when it holds none", async () => {
  renderApp({
    path: "/serving",
    handlers: [
      getGetServingMockHandler({
        ...seedbox,
        since: new Date().toISOString(),
        holding: [],
        seeding: 1,
      }),
      http.get("*/api/v1/session", unreachable),
    ],
  });
  await expect.element(page.getByText("Seeding 1 torrent.")).toBeVisible();
});

// A Serving Worker answers for itself while its Controller can't be reached,
// and before its Serving starts, as after it stops being the Controller.
test.each([
  {
    path: "/serving",
    heading: /hasn't been able to reach/u,
    handlers: [
      getGetServingMockHandler({ ...seedbox, since: new Date().toISOString() }),
      http.get("*/api/v1/session", unreachable),
      http.get("*/api/v1/status", unreachable),
    ],
  },
  {
    path: "/worker",
    heading: "This Node is a Worker. Manage it from its Controller.",
    handlers: workerNode,
  },
])(
  "$path goes back to the app once the Controller answers",
  async ({ path, heading, handlers }) => {
    const { router } = renderApp({ path, handlers });
    await expect.element(page.getByRole("heading", { name: heading })).toBeVisible();
    worker.use(
      signedOut,
      getGetStatusMockHandler({ claim: "controller", passkeys: noPasskeys, startedAt }),
    );
    await expect
      .element(page.getByRole("heading", { name: "Sign in to SlipStream" }), { timeout: 10_000 })
      .toBeVisible();
    expect(router.state.location.href).toBe("/sign-in?redirect=%2F");
  },
);

test("/worker on a Controller with no session goes to sign-in", async () => {
  const { router } = renderApp({ path: "/worker", handlers: [signedOut] });
  await expect.element(page.getByRole("heading", { name: "Sign in to SlipStream" })).toBeVisible();
  expect(router.state.location.href).toBe("/sign-in");
});

test("a Worker that can't reach its Controller pairs again with its log's Setup code and a Join Code", async () => {
  const sent: { setupCode: string | null; body: unknown }[] = [];
  renderApp({
    path: "/worker",
    handlers: [
      getGetServingMockHandler({ ...seedbox, since: new Date().toISOString() }),
      ...workerNode,
      http.post("*/api/v1/setup/worker", async ({ request }) => {
        sent.push({ setupCode: request.headers.get("X-Setup-Code"), body: await request.json() });
        return sent.length === 1
          ? problem(403, "setup_code_wrong", "Wrong Setup code")
          : HttpResponse.json({ state: "joined", nodeId: "n" }, { status: 201 });
      }),
    ],
  });
  await userEvent.fill(page.getByLabelText("Setup code"), "abcd-efgh-jklm");
  await userEvent.fill(page.getByLabelText("Join Code"), "SLJ1-ABCD");
  await userEvent.click(page.getByRole("button", { name: "Pair again" }));
  await expect.element(page.getByText("That isn't this Node's newest Setup code.")).toBeVisible();
  await userEvent.fill(page.getByLabelText("Setup code"), "WXYZ-2345-6789");
  await userEvent.click(page.getByRole("button", { name: "Pair again" }));
  await expect
    .element(page.getByText("seedbox joined the new Controller and restarts now."))
    .toBeVisible();
  expect(sent).toEqual([
    { setupCode: "ABCDEFGHJK1M", body: { code: "SLJ1-ABCD" } },
    { setupCode: "WXYZ23456789", body: { code: "SLJ1-ABCD" } },
  ]);
});
