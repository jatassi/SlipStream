import { http } from "msw";
import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import { liveServer } from "../../test/live-server";
import { nodeSystems, restarts } from "../../test/node-system";
import { home, homeId, homeSystem, nodesAre, seedbox, seedboxId } from "../../test/nodes";
import { renderApp } from "../../test/render-app";
import { asPhone } from "../../test/viewport";
import { worker } from "../../test/worker";
import { paletteShortcut } from "../palette-state";

const said =
  "The web app reconnects automatically. Downloads and imports pause, then resume where they stopped.";
const confirm = (name: string) => page.getByRole("dialog", { name });

test("the account menu asks before restarting SlipStream, and Cancel restarts nothing", async () => {
  const restart = restarts();
  renderApp({ path: "/library", handlers: [...nodeSystems().handlers, restart.handler] });
  await userEvent.click(page.getByRole("button", { name: /^Account/u }));
  await expect
    .element(page.getByRole("menu"))
    .toMatchTextContent(/Startup animation.*Restart SlipStream….*Sign out$/u);
  await userEvent.click(page.getByRole("menuitem", { name: "Restart SlipStream…" }));

  await expect.element(confirm("Restart SlipStream?")).toMatchTextContent(said);
  await expect
    .element(confirm("Restart SlipStream?").getByRole("button", { name: "Restart" }))
    .toBeVisible();
  await userEvent.click(page.getByRole("button", { name: "Cancel" }));
  await expect.element(confirm("Restart SlipStream?")).not.toBeInTheDocument();
  expect(restart.asked).toEqual([]);
});

test("the palette runs Restart SlipStream…", async () => {
  renderApp({ path: "/library", handlers: nodeSystems().handlers });
  const [modifier] = paletteShortcut.keys.split("+");
  await expect.element(page.getByRole("banner")).toBeVisible();
  await userEvent.keyboard(`{${modifier}>}k{/${modifier}}`);
  await userEvent.keyboard("restart");
  await userEvent.click(page.getByRole("option", { name: "Restart SlipStream…" }));
  await expect.element(confirm("Restart SlipStream?")).toMatchTextContent(said);
  await userEvent.click(page.getByRole("button", { name: "Cancel" }));
});

test("More on a phone offers Restart SlipStream…", async () => {
  await asPhone();
  renderApp({ path: "/library", handlers: nodeSystems().handlers });
  await userEvent.click(page.getByRole("button", { name: "More" }));
  const more = page.getByRole("dialog", { name: "More" });
  await userEvent.click(more.getByRole("button", { name: "Restart SlipStream…" }));
  await expect.element(confirm("Restart SlipStream?")).toMatchTextContent(said);
  await userEvent.click(confirm("Restart SlipStream?").getByRole("button", { name: "Cancel" }));
});

test("a Worker restarted from Nodes shows Restarting until its link is up again", async () => {
  const server = liveServer();
  const restart = restarts();
  const seedboxUp = {
    ...seedbox,
    link: { state: "up", since: "2026-10-12T10:00:00Z" },
    standing: "in-step",
  } as const;
  const app = renderApp({
    path: `/nodes/${seedboxId}`,
    handlers: [
      ...server.handlers,
      nodesAre(home, seedboxUp),
      ...nodeSystems({ systems: { [homeId]: homeSystem, [seedboxId]: homeSystem } }).handlers,
      restart.handler,
    ],
  });
  await expect.poll(() => app.live.getState()).toBe("open");
  await userEvent.click(page.getByRole("button", { name: "Restart", exact: true }));
  await expect.element(confirm("Restart seedbox?")).toMatchTextContent(said);
  await userEvent.click(confirm("Restart seedbox?").getByRole("button", { name: "Restart" }));

  await expect.element(page.getByText("seedbox is restarting…")).toBeVisible();
  expect(restart.asked).toEqual([seedboxId]);
  await expect
    .element(page.getByRole("combobox", { name: "Node" }))
    .toHaveTextContent("Restarting seedbox");
  await expect.element(page.getByRole("button", { name: "Restart", exact: true })).toBeDisabled();

  const back = new Date(Date.now() + 1000).toISOString();
  worker.use(
    nodesAre(home, { ...seedbox, link: { state: "up", since: back }, standing: "in-step" }),
  );
  server.clients[0]?.send({ event: "nodes.changed", data: { nodeId: seedboxId } });
  await expect.element(page.getByText("127.0.0.2:8080")).toBeVisible();
  await expect.element(page.getByText("seedbox is restarting…")).not.toBeInTheDocument();

  worker.use(
    nodesAre(home, { ...seedbox, link: { state: "down", since: "2026-10-12T11:00:00Z" } }),
  );
  server.clients[0]?.send({ event: "nodes.changed", data: { nodeId: seedboxId } });
  await expect
    .element(page.getByRole("combobox", { name: "Node" }))
    .toHaveTextContent("Offline seedbox");
  await expect.element(page.getByText("seedbox is restarting…")).not.toBeInTheDocument();
});

test("a restart onto a new port links to it when the browser reached the Node on its port, and doesn't poll", async () => {
  const restart = restarts({ boundPort: Number(location.port), nextPort: 9000 });
  let polls = 0;
  renderApp({
    path: `/nodes/${homeId}`,
    handlers: [
      ...nodeSystems().handlers,
      restart.handler,
      http.get("*/api/v1/system", () => {
        polls += restart.asked.length;
      }),
    ],
  });
  await userEvent.click(page.getByRole("button", { name: "Restart", exact: true }));
  await userEvent.click(page.getByRole("dialog").getByRole("button", { name: "Restart" }));

  await expect.element(page.getByText("SlipStream is moving to port 9000")).toBeVisible();
  const next = new URL(location.href);
  next.port = "9000";
  await expect
    .element(page.getByRole("button", { name: "Open SlipStream on port 9000" }))
    .toHaveAttribute("href", next.href);
  expect(polls).toBe(0);
});
