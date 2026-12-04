import { expect, test } from "vitest";

import {
  getGetContentTypeSettingsQueryKey,
  getListContentTypesQueryKey,
} from "../api/gen/query/works/works";
import { liveServer, seeded, synced } from "../test/live-server";
import { renderApp } from "../test/render-app";

test("works.content-types-changed reads the types and the named type's settings again", async () => {
  const server = liveServer();
  const app = renderApp({ path: "/settings", handlers: server.handlers });
  await synced(app);
  const invalidated = seeded(app, {
    types: getListContentTypesQueryKey(),
    films: getGetContentTypeSettingsQueryKey("films"),
    shows: getGetContentTypeSettingsQueryKey("shows"),
  });
  server.clients[0]?.send({ event: "works.content-types-changed", data: { contentType: "films" } });
  await expect.poll(invalidated).toEqual({ types: true, films: true, shows: false });
});
