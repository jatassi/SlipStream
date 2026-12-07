import { expect, test } from "vitest";

import {
  getGetCurrentIntakeRunQueryKey,
  getGetIntakeFoundQueryKey,
  getListIntakeRowsQueryKey,
} from "../api/gen/query/intake/intake";
import { liveServer, seeded, synced } from "../test/live-server";
import { renderApp } from "../test/render-app";

const run = "1b3d5f7a-9c1e-4a3c-8e5a-7c9e1b3d5f7a";

test("intake.changed invalidates the current run and its rows, not what the Nodes found", async () => {
  const server = liveServer();
  const app = renderApp({ path: "/library", handlers: server.handlers });
  await synced(app);
  const invalidated = seeded(app, {
    current: getGetCurrentIntakeRunQueryKey(),
    rows: getListIntakeRowsQueryKey(run, { kind: "client" }),
    found: getGetIntakeFoundQueryKey({ source: "slipstream-v1" }),
  });

  server.clients[0]?.send({ event: "intake.changed", data: { run, state: "ready" } });
  await expect.poll(invalidated).toEqual({ current: true, rows: true, found: false });
});
