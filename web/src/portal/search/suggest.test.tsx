import { HttpResponse, http } from "msw";
import { expect, onTestFinished, test, vi } from "vitest";
import { page, userEvent } from "vitest/browser";

import {
  getGetMyRequestsStatusMockHandler,
  getListMyRequestsMockHandler,
} from "../../api/gen/query/requests/requests.msw";
import { getListContentTypesMockHandler } from "../../api/gen/query/works/works.msw";
import { cinema } from "../../test/library";
import { renderApp } from "../../test/render-app";

type Read = { path: string; words: string; signal: AbortSignal | undefined };

// The browser's suggestion reads with their abort signals. Every read but the
// newest words' and the page's own library waits until the test ends.
function suggestionReads(newest: string) {
  const reads: Read[] = [];
  const fetchFirst = globalThis.fetch.bind(globalThis);
  vi.spyOn(globalThis, "fetch").mockImplementation((input, init) => {
    const url = new URL(input instanceof Request ? input.url : String(input), location.href);
    const words = url.searchParams.get("q") ?? url.searchParams.get("query");
    if (words !== null) {
      reads.push({ path: url.pathname, words, signal: init?.signal ?? undefined });
    }
    return fetchFirst(input, init);
  });
  let end!: () => void;
  const ended = new Promise<void>((resolve) => {
    end = resolve;
  });
  onTestFinished(end);
  const answer = async ({ request }: { request: Request }) => {
    const url = new URL(request.url);
    const words = url.searchParams.get("q") ?? url.searchParams.get("query") ?? "";
    if (words !== newest && words !== "") {
      await ended;
    }
    return HttpResponse.json(
      url.pathname.endsWith("/search") ? { results: [], missing: [] } : { rows: [] },
    );
  };
  return {
    reads,
    handlers: [
      http.get("*/api/v1/account/library", answer),
      http.get("*/api/v1/account/requests/search", answer),
    ],
  };
}

const portal = [
  getListContentTypesMockHandler({ contentTypes: [cinema] }),
  getGetMyRequestsStatusMockHandler({
    autoApprove: false,
    emailWhenReady: false,
    mailSetUp: true,
    open: true,
    types: [
      {
        contentType: cinema.id,
        limit: null,
        noun: cinema.work,
        renewsAt: "2026-12-07T00:00:00Z",
        used: 0,
      },
    ],
    zone: "UTC",
  }),
  getListMyRequestsMockHandler({
    counts: { pending: 0, inProgress: 0, available: 0, denied: 0 },
    rows: [],
  }),
];

test("a newer keystroke aborts both older suggestion reads", async () => {
  const { reads, handlers } = suggestionReads("salt");
  renderApp({ path: "/portal/search", handlers: [...portal, ...handlers] });
  const field = page.getByRole("combobox", { name: "Search" });
  await userEvent.type(field, "sal");
  await expect
    .poll(() => reads.filter(({ words }) => words === "sal").map(({ path }) => path))
    .toEqual(
      expect.arrayContaining(["/api/v1/account/library", "/api/v1/account/requests/search"]),
    );
  await userEvent.type(field, "t");
  await expect
    .poll(() =>
      reads.map(({ path, words, signal }) => ({ path, words, aborted: signal?.aborted === true })),
    )
    .toEqual(
      expect.arrayContaining([
        { path: "/api/v1/account/library", words: "sal", aborted: true },
        { path: "/api/v1/account/requests/search", words: "sal", aborted: true },
        { path: "/api/v1/account/library", words: "salt", aborted: false },
        { path: "/api/v1/account/requests/search", words: "salt", aborted: false },
      ]),
    );
});
