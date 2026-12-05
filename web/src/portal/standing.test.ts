import { expect, test } from "vitest";

import type { RequestsBrief, RequestsMemberRequest, RequestsStanding } from "../api/gen/model";
import { isoDay } from "../format/days";
import { anthologies } from "../test/anthology";
import { cinema } from "../test/library";
import type { MemberContext } from "./context";
import { type MineIndex, keyOf, noMine } from "./mine";
import { type Action, type Place, actionOf, placeOf } from "./standing";
import { viewOf } from "./views";

const ref = keyOf(anthologies.id, "shelf");

const brief = (over: Partial<RequestsBrief>): RequestsBrief => ({
  id: "r1",
  stage: "approved",
  delayed: false,
  unreleased: false,
  releaseDay: null,
  progress: null,
  gone: false,
  mine: false,
  following: false,
  requester: "Lin",
  ...over,
});

const standing = (over: Partial<RequestsStanding>): RequestsStanding => ({
  workId: "w1",
  availability: "none",
  ready: { levels: [], items: 0, playable: 0, released: 0 },
  unreleased: false,
  releaseDay: null,
  request: null,
  ...over,
});

const own = (over: Partial<RequestsMemberRequest>): MineIndex =>
  new Map([
    [
      ref,
      {
        id: "mine",
        contentType: anthologies.id,
        key: "shelf",
        workId: "w1",
        label: "The Long Shelf",
        poster: null,
        picks: { levels: [], items: [] },
        future: true,
        watchers: 0,
        stage: "downloading",
        levels: [],
        delayed: false,
        unreleased: false,
        releaseDay: null,
        gone: false,
        progress: { done: 1, total: 4 },
        madeAt: "2026-12-01T00:00:00Z",
        decidedAt: "2026-12-01T00:00:00Z",
        availableAt: null,
        requester: "Sam",
        mine: true,
        following: false,
        approval: null,
        deniedBy: null,
        ...over,
      },
    ],
  ]);

const ready = {
  levels: [{ key: "v1", label: "Volume 1", number: 1 }],
  items: 0,
  playable: 0,
  released: 0,
};

test.each<[string, RequestsStanding, MineIndex, Place]>([
  [
    "playable wins over an active Request",
    standing({ availability: "playable", request: brief({ stage: "downloading" }) }),
    noMine,
    { kind: "ready" },
  ],
  [
    "an active Request wins over partly",
    standing({ availability: "partly", ready, request: brief({ stage: "searching" }) }),
    noMine,
    { kind: "searching", who: "other", id: "r1" },
  ],
  [
    "the caller's own live Request wins over a stale brief",
    standing({ request: null }),
    own({}),
    { kind: "downloading", who: "mine", id: "mine", progress: 0.25 },
  ],
  [
    "an ended Request in the live lists leaves the served brief",
    standing({ request: brief({ stage: "pending" }) }),
    own({ stage: "available" }),
    { kind: "pending", who: "other", id: "r1", out: null },
  ],
  [
    "a followed Request",
    standing({ request: brief({ following: true, stage: "processing" }) }),
    noMine,
    { kind: "processing", who: "following", id: "r1" },
  ],
  [
    "Delayed while searching",
    standing({ request: brief({ delayed: true }) }),
    noMine,
    { kind: "delayed", who: "other", id: "r1", at: "searching" },
  ],
  [
    "an undated approved Request",
    standing({ request: brief({ unreleased: true }) }),
    noMine,
    { kind: "unreleased", who: "other", id: "r1", out: { day: null } },
  ],
  [
    "Pending on a Work the catalog dates",
    standing({
      workId: null,
      unreleased: true,
      releaseDay: "2099-03-14",
      request: brief({ stage: "pending", mine: true }),
    }),
    noMine,
    { kind: "pending", who: "mine", id: "r1", out: { day: isoDay("2099-03-14") } },
  ],
  [
    "partly",
    standing({ availability: "partly", ready }),
    noMine,
    { kind: "partly", ready, type: anthologies.id },
  ],
  [
    "the caller's own denied Request",
    standing({ workId: null, request: brief({ stage: "denied", mine: true }) }),
    noMine,
    { kind: "denied", reason: "", by: null },
  ],
  [
    "an ended Request whose Work is gone",
    standing({ workId: null, request: brief({ gone: true, mine: true }) }),
    noMine,
    { kind: "gone", who: "mine", type: anthologies.id },
  ],
  [
    "nothing, not out yet and undated",
    standing({ workId: null, unreleased: true }),
    noMine,
    { kind: "absent", out: { day: null } },
  ],
  ["nothing", standing({ workId: null }), noMine, { kind: "absent", out: null }],
])("placeOf: %s", (_, given, mine, place) => {
  expect(placeOf(given, ref, mine)).toEqual(place);
});

const ctx: MemberContext = {
  today: isoDay("2026-12-03"),
  gate: "open",
  admin: false,
  types: [anthologies, cinema],
};

const who = { who: "mine", id: "r1" } as const;

const someReady = { ...ready, released: 4, playable: 3 };

test.each<[Place, string | null, number | null, number]>([
  [{ kind: "absent", out: null }, null, null, 1],
  [{ kind: "pending", ...who, out: null }, "Pending", null, 0],
  [{ kind: "pending", ...who, out: { day: isoDay("2099-03-14") } }, "Pending · Out", null, 0],
  [{ kind: "searching", ...who }, "Searching", null, 0],
  [{ kind: "unreleased", ...who, out: { day: isoDay("2099-03-14") } }, "Out", null, 0],
  [{ kind: "unreleased", ...who, out: { day: null } }, "Not out yet", null, 0],
  [{ kind: "downloading", ...who, progress: 0.42 }, "Downloading 42%", 0.42, 0],
  [{ kind: "processing", ...who }, "Processing", null, 0],
  [{ kind: "delayed", ...who, at: "downloading" }, "Delayed", null, 0],
  [
    { kind: "partly", ready: someReady, type: anthologies.id },
    "Volume 1 ready to watch",
    null,
    0.75,
  ],
  [{ kind: "ready" }, "Ready to watch", null, 1],
  [{ kind: "denied", reason: "", by: null }, "Denied", null, 1],
  [{ kind: "gone", who: "mine", type: anthologies.id }, null, null, 1],
])("placeViews: %o reads %s", (place, caption, progress, met) => {
  const view = viewOf(place, ctx);
  if (caption === null) {
    expect(view.caption).toBeNull();
    expect(view.label("Heat")).toBe("Heat");
  } else {
    expect(view.caption?.startsWith(caption)).toBe(true);
    expect(view.label("Heat")).toBe(
      place.kind === "downloading" ? `${view.caption}, Heat` : `Heat, ${view.caption}`,
    );
  }
  expect(view.poster.progress).toBe(progress);
  expect(view.poster.met).toBe(met);
});

test.each<[string | null, string]>([
  ["Ada Okafor", "Ada Okafor denied this Request."],
  [null, "An Admin denied this Request."],
])("a denial by %s reads %s", (by, line) => {
  expect(viewOf({ kind: "denied", reason: "Not on disc yet", by }, ctx).trail?.line).toBe(line);
});

const other = { who: "other", id: "r1" } as const;

test.each<[string, Place, string, MemberContext["gate"], Action, boolean?]>([
  [
    "someone else's Request on a one-Item Work",
    { kind: "pending", ...other, out: null },
    cinema.id,
    "open",
    { kind: "follow", id: "r1" },
  ],
  [
    "someone else's Request on a Work of many Items",
    { kind: "pending", ...other, out: null },
    anthologies.id,
    "open",
    { kind: "request-more" },
  ],
  [
    "someone else's Request with Requests off",
    { kind: "searching", ...other },
    anthologies.id,
    "off",
    { kind: "none" },
  ],
  [
    "a followed Request on a Work of many Items",
    { kind: "searching", who: "following", id: "r1" },
    anthologies.id,
    "open",
    { kind: "following", id: "r1" },
  ],
  [
    "the caller's own Request",
    { kind: "searching", ...who },
    anthologies.id,
    "open",
    { kind: "none" },
  ],
  [
    "the caller's own Request with Items left to request",
    { kind: "pending", ...who, out: null },
    anthologies.id,
    "open",
    { kind: "request-more" },
    true,
  ],
  [
    "the caller's own Request with Items left and Requests off",
    { kind: "pending", ...who, out: null },
    anthologies.id,
    "off",
    { kind: "none" },
    true,
  ],
  [
    "partly ready to watch",
    { kind: "partly", ready, type: anthologies.id },
    anthologies.id,
    "open",
    { kind: "request-more" },
  ],
])("actionOf: %s", (_, place, contentType, gate, action, more = false) => {
  expect(actionOf(place, { contentType, standing: standing({}), more }, { ...ctx, gate })).toEqual(
    action,
  );
});
