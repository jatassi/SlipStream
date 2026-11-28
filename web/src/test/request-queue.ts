import { HttpResponse, http } from "msw";
import { z } from "zod";

import type {
  RequestsAdminRequest,
  RequestsDetail,
  RequestsOutcomes,
  RequestsViewCounts,
} from "../api/gen/model";

const api = "/api/v1/requests";

export type RequestView = "pending" | "in-progress" | "available" | "denied";

export type RequestWrite = { readonly path: string; readonly body: unknown };

const base = {
  contentType: "cinema",
  workId: null,
  poster: null,
  future: false,
  watchers: 0,
  levels: [],
  delayed: false,
  releaseDay: null,
  gone: false,
  progress: null,
  madeAt: "2026-11-20T09:00:00Z",
  decidedAt: null,
  availableAt: null,
  approval: null,
  decidedBy: null,
  delayedWhy: [],
  blocked: null,
} satisfies Partial<RequestsAdminRequest>;

/** A Request for a whole one-Item Work, by Sam unless requester says otherwise. */
export function queueRow(
  id: string,
  label: string,
  more: Partial<RequestsAdminRequest> = {},
): RequestsAdminRequest {
  return {
    ...base,
    id,
    key: `tmdb:${id.slice(-4)}`,
    label,
    picks: { levels: [], items: [] },
    stage: "pending",
    requester: {
      id: "0199f3c0-5555-7000-8000-000000000001",
      name: "Sam",
      disabled: false,
    },
    ...more,
  };
}

export const arrival = queueRow("0199f3c0-1111-7000-8000-00000000a001", "Arrival", {
  note: "The extended cut if there is one",
});
export const heat = queueRow("0199f3c0-1111-7000-8000-00000000a002", "Heat", {
  requester: null,
});
export const ronin = queueRow("0199f3c0-1111-7000-8000-00000000a003", "Ronin", {
  stage: "searching",
  approval: "auto",
  decidedAt: "2026-11-20T09:00:00Z",
  delayed: true,
  delayedWhy: ["no_file"],
});
export const orchard = queueRow("0199f3c0-1111-7000-8000-00000000a004", "The Quiet Orchard", {
  stage: "available",
  approval: "admin",
  decidedBy: "Ada",
  decidedAt: "2026-11-20T10:00:00Z",
  availableAt: "2026-11-21T10:00:00Z",
});
export const bare = queueRow("0199f3c0-1111-7000-8000-00000000a005", "Bare Branches", {
  stage: "denied",
  decidedBy: "Ada",
  decidedAt: "2026-11-20T10:00:00Z",
  reason: "Already on disc",
});

export const queueViews: Record<RequestView, RequestsAdminRequest[]> = {
  pending: [arrival, heat],
  "in-progress": [ronin],
  available: [orchard],
  denied: [bare],
};

function countsOf(views: Record<RequestView, RequestsAdminRequest[]>): RequestsViewCounts {
  return {
    pending: views.pending.length,
    inProgress: views["in-progress"].length,
    available: views.available.length,
    denied: views.denied.length,
    delayed: views["in-progress"].filter(({ delayed }) => delayed).length,
  };
}

function detailOf(row: RequestsAdminRequest): RequestsDetail {
  return {
    ...row,
    inLibrary: row.workId !== null,
    defaults: {
      profileId: "0199e1f2-7a3b-7c4d-8e5f-000000000001",
      rootId: "0199e1f2-7a3b-7c4d-8e5f-000000000002",
    },
    gonePicks: [],
    work: null,
    searchItems: 1,
  };
}

const viewSchema = z.enum(["pending", "in-progress", "available", "denied"]);
const bodySchema = z.record(z.string(), z.unknown());

type Find = (id: unknown) => RequestsAdminRequest | undefined;
type Write = (path: string, request: Request) => Promise<Record<string, unknown>>;

const notFound = () =>
  HttpResponse.json(
    { status: 404, code: "not_found", title: "No Request has this id" },
    { status: 404, headers: { "Content-Type": "application/problem+json" } },
  );

const readHandlers = (views: Record<RequestView, RequestsAdminRequest[]>, find: Find) => [
  http.get(`*${api}`, ({ request }) => {
    const view = viewSchema.parse(new URL(request.url).searchParams.get("view") ?? "pending");
    return HttpResponse.json({ rows: views[view], counts: countsOf(views) });
  }),
  http.get(`*${api}/:id`, ({ params }) => {
    const row = find(params["id"]);
    return row === undefined ? notFound() : HttpResponse.json(detailOf(row));
  }),
];

const batchHandler = (
  find: Find,
  write: Write,
  path: string,
  done: "approved" | "denied" | "deleted",
) =>
  http.post(`*${api}/${path}`, async ({ request }) => {
    const body = await write(path, request);
    const ids = z.array(z.string()).parse(body["ids"]);
    const results: RequestsOutcomes = {
      results: ids.map((id) => ({
        id,
        outcome: find(id) === undefined ? "not_found" : done,
      })),
    };
    return HttpResponse.json(results);
  });

const decideHandlers = (find: Find, write: Write) => [
  batchHandler(find, write, "approve", "approved"),
  batchHandler(find, write, "deny", "denied"),
  batchHandler(find, write, "delete", "deleted"),
  http.post(`*${api}/:id/approve`, async ({ request, params }) => {
    await write(`approve ${String(params["id"])}`, request);
    const row = find(params["id"]);
    if (row === undefined) {
      return notFound();
    }
    const workId = row.workId ?? "0199f3c0-2222-7000-8000-000000000001";
    return HttpResponse.json({
      request: {
        ...row,
        stage: "searching",
        approval: "admin",
        decidedBy: "Ada",
        workId,
      },
      workId,
      itemIds: [],
    });
  }),
  http.post(`*${api}/:id/deny`, async ({ request, params }) => {
    await write(`deny ${String(params["id"])}`, request);
    return find(params["id"]) === undefined ? notFound() : new HttpResponse(null, { status: 204 });
  }),
  http.delete(`*${api}/:id`, async ({ request, params }) => {
    await write(`delete ${String(params["id"])}`, request);
    return find(params["id"]) === undefined ? notFound() : new HttpResponse(null, { status: 204 });
  }),
];

/**
 * The Admin's Requests API over a fixed snapshot of each view: lists and
 * details read it as given, and every decision is recorded in writes and
 * answers as though it went through, without moving any row.
 */
export function requestQueue(views: Record<RequestView, RequestsAdminRequest[]> = queueViews) {
  const writes: RequestWrite[] = [];
  const write: Write = async (path, request) => {
    const text = await request.text();
    const body = bodySchema.parse(text === "" ? {} : JSON.parse(text));
    writes.push({ path, body });
    return body;
  };
  const every = Object.values(views).flat();
  const find: Find = (id) => every.find((row) => row.id === id);
  return {
    handlers: [...decideHandlers(find, write), ...readHandlers(views, find)],
    writes,
    counts: countsOf(views),
  };
}
