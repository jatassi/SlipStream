import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import type { ConversionsConversionList, ConversionsConversionRow } from "../api/gen/model";
import { getListConversionsMockHandler } from "../api/gen/query/conversions/conversions.msw";
import { getListContentTypesMockHandler } from "../api/gen/query/works/works.msw";
import { anthologies } from "../test/anthology";
import { renderApp } from "../test/render-app";

const waiting = (id: string, title: string, movable = true): ConversionsConversionRow => ({
  kind: "conversion",
  id,
  action: "make",
  stage: "queued",
  lane: "new",
  movable,
  work: { id: `${id}-work`, title, type: anthologies.id },
  items: [],
  target: { id: "720p-mobile", name: "720p mobile" },
  source: {
    fileId: `${id}-file`,
    name: `${title}.mkv`,
    targetId: "1080p",
    target: "1080p",
    edition: "any",
  },
  node: { id: "home", name: "home" },
  progress: null,
  pausedBy: null,
  wait: { code: "copying", node: { id: "home", name: "home" } },
  start: null,
  finish: null,
  failure: null,
  attempts: [],
});

const words = "The 720p mobile Conversion of Ronin failed on home and den.";
const failed: ConversionsConversionRow = {
  ...waiting("ronin", "Ronin", false),
  stage: "failed",
  failure: { class: "run", code: "encoder", detail: "", nodes: ["home", "den"], words },
};

const list: ConversionsConversionList = {
  counts: { converting: 0, paused: 0, waiting: 2, failed: 1, clearsAt: null },
  attention: [failed],
  converting: [],
  next: [
    {
      lane: "new",
      rows: [waiting("heat", "Heat", false), waiting("orchard", "The Quiet Orchard")],
    },
  ],
  cursor: null,
};

function conversionsServer() {
  const bands: (string | null)[] = [];
  return {
    bands,
    handlers: [
      getListContentTypesMockHandler({ contentTypes: [] }),
      getListConversionsMockHandler(({ request }) => {
        bands.push(new URL(request.url).searchParams.get("band"));
        return list;
      }),
    ],
  };
}

test("the band filter asks for one band", async () => {
  const server = conversionsServer();
  const { router } = renderApp({ path: "/activity/conversions", handlers: server.handlers });
  const lane = page.getByRole("list", { name: "New" });
  await expect.element(lane.getByRole("link", { name: "The Quiet Orchard" })).toBeVisible();
  expect(server.bands).toEqual([null]);

  await userEvent.click(
    page.getByRole("radiogroup", { name: "Show" }).getByRole("radio", { name: /Up next/u }),
  );
  await expect.poll(() => router.state.location.search).toMatchObject({ band: "next" });
  await expect.poll(() => server.bands).toEqual([null, "next"]);
});

test("a failed Conversion reads in the server's words", async () => {
  renderApp({ path: "/activity/conversions", handlers: conversionsServer().handlers });
  await expect
    .element(
      page.getByRole("region", { name: "Needs attention" }).getByText(words, { exact: true }),
    )
    .toBeVisible();
});

test("Move up is offered only where the server says it would move the row", async () => {
  renderApp({ path: "/activity/conversions", handlers: conversionsServer().handlers });
  const lane = page.getByRole("list", { name: "New" });
  await expect
    .element(lane.getByRole("button", { name: "Move up The Quiet Orchard" }))
    .toBeVisible();
  await expect.element(lane.getByRole("button", { name: "Move up Heat" })).not.toBeInTheDocument();
});
