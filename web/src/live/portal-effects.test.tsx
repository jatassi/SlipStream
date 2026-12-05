import { expect, test } from "vitest";

import { getGetMemberSubtitlesQueryKey } from "../api/gen/query/subtitles/subtitles";
import { liveServer, seeded, synced } from "../test/live-server";
import { renderApp } from "../test/render-app";

test("subtitles.my-reports-changed refreshes only that Work's subtitles as a Member reads them", async () => {
  const server = liveServer();
  const app = renderApp({ path: "/library", handlers: server.handlers });
  await synced(app);
  const invalidated = seeded(app, {
    heat: getGetMemberSubtitlesQueryKey("movie", "949"),
    other: getGetMemberSubtitlesQueryKey("movie", "550"),
    series: getGetMemberSubtitlesQueryKey("series", "949"),
  });
  server.clients[0]?.send({
    event: "subtitles.my-reports-changed",
    data: { contentType: "movie", workKey: "949", itemKey: "949" },
  });
  await expect.poll(invalidated).toEqual({ heat: true, other: false, series: false });
});
