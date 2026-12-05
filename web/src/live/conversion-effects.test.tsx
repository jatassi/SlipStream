import { expect, test } from "vitest";

import { getGetWorkCellsQueryKey, getListWorkFilesQueryKey } from "../api/gen/query/files/files";
import { getListGrabsQueryKey } from "../api/gen/query/grabs/grabs";
import { liveServer, seeded, synced } from "../test/live-server";
import { renderApp } from "../test/render-app";

const orchard = "3c1e9a52-7b4d-4f0e-8a6c-2d5b9e1f7a03";
const harvest = "5d7f9b1c-3e5a-4c7e-9f1b-3d5f7a9c1e2b";

test("conversions.changed invalidates the Grabs and only its Works' cells and files", async () => {
  const server = liveServer();
  const app = renderApp({ path: "/nodes", handlers: server.handlers });
  await synced(app);
  const invalidated = seeded(app, {
    grabs: getListGrabsQueryKey(),
    cells: getGetWorkCellsQueryKey(orchard),
    files: getListWorkFilesQueryKey(orchard),
    otherFiles: getListWorkFilesQueryKey(harvest),
  });

  server.clients[0]?.send({
    event: "conversions.changed",
    data: { conversionIds: [], groupIds: [], workIds: [orchard] },
  });
  await expect.poll(invalidated).toEqual({
    grabs: true,
    cells: true,
    files: true,
    otherFiles: false,
  });
});
