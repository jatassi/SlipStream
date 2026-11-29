import { expect, test } from "vitest";

import { getGetBackupSettingsQueryKey } from "../api/gen/query/backups/backups";
import {
  getGetUpdateSettingsQueryKey,
  getGetUpdatesQueryKey,
  getPreviewRollbackQueryKey,
  getPreviewUpdateQueryKey,
} from "../api/gen/query/updates/updates";
import { liveServer, seeded, synced } from "../test/live-server";
import { renderApp } from "../test/render-app";

test("updates.changed invalidates every Updates read and the Update settings, and nothing else", async () => {
  const server = liveServer();
  const app = renderApp({ path: "/library", handlers: server.handlers });
  await synced(app);
  const invalidated = seeded(app, {
    updates: getGetUpdatesQueryKey(),
    preview: getPreviewUpdateQueryKey(),
    rollback: getPreviewRollbackQueryKey(),
    settings: getGetUpdateSettingsQueryKey(),
    backupSettings: getGetBackupSettingsQueryKey(),
  });

  server.clients[0]?.send({ event: "updates.changed", data: {} });
  await expect.poll(invalidated).toEqual({
    updates: true,
    preview: true,
    rollback: true,
    settings: true,
    backupSettings: false,
  });
});
