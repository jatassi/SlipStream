import { expect, test } from "vitest";

import type { RequestsBrief, RequestsMemberWork, RequestsWorkItem } from "../../api/gen/model";
import { isoDay } from "../../format/days";
import { anthologies } from "../../test/anthology";
import type { MemberContext } from "../context";
import type { MineCounts } from "../mine";
import { type SheetFacts, pickShape, sheetFacts } from "./facts";
import { type PickEvent, type Picks, emptyPicks, pickReducer } from "./picks";

const ctx: MemberContext = {
  today: isoDay("2026-12-03"),
  gate: "open",
  admin: false,
  types: [anthologies],
};

const noorsPending: RequestsBrief = {
  id: "noor",
  stage: "pending",
  delayed: false,
  unreleased: false,
  releaseDay: null,
  progress: null,
  gone: false,
  mine: false,
  following: false,
  requester: "Noor",
};

const story = (key: string, over: Partial<RequestsWorkItem> = {}): RequestsWorkItem => ({
  key,
  label: key,
  playable: false,
  released: true,
  releaseDay: null,
  request: null,
  cuts: [],
  ...over,
});

const later = { released: false, releaseDay: "2099-03-14" };

const work: RequestsMemberWork = {
  contentType: anthologies.id,
  key: "shelf",
  label: "The Long Shelf",
  year: 2020,
  overview: "",
  poster: null,
  fields: [],
  ratings: [],
  grows: true,
  inLibrary: true,
  openIn: [],
  requests: [],
  items: [],
  standing: {
    workId: "w1",
    availability: "partly",
    ready: { levels: [], items: 1, playable: 0, released: 0 },
    unreleased: false,
    releaseDay: null,
    request: null,
  },
  levels: [
    { key: "x", label: "Extras", aside: true, items: [story("x1", { request: noorsPending })] },
    {
      key: "v1",
      label: "Volume 1",
      aside: false,
      items: [story("v1s1", { playable: true }), story("v1s2")],
    },
    {
      key: "v2",
      label: "Volume 2",
      aside: false,
      items: [story("v2s1", later), story("v2s2", { released: false, releaseDay: null })],
    },
  ],
};

const none: MineCounts = { pending: 0, inProgress: 0, available: 0, denied: 0, total: 0 };
const one: MineCounts = { ...none, pending: 1, total: 1 };

type Expected = Pick<SheetFacts, "submit" | "empty" | "outDay" | "teaches"> & {
  notOut: boolean;
  checks: readonly (boolean | "mixed")[];
};

test.each<[string, readonly PickEvent[], MineCounts, Expected]>([
  [
    "nothing picked",
    [],
    none,
    {
      submit: "Pick a volume or story",
      empty: true,
      notOut: false,
      outDay: null,
      teaches: true,
      checks: [false, false, false],
    },
  ],
  [
    "a level not out yet",
    [{ level: "v2", on: true }],
    one,
    {
      submit: "Request volume 2 for when it's out",
      empty: false,
      notOut: true,
      outDay: isoDay("2099-03-14"),
      teaches: false,
      checks: [false, true, false],
    },
  ],
  [
    "one Item of a level is mixed",
    [{ item: "v2s2", on: true }],
    one,
    {
      submit: "Request 1 story for when it's out",
      empty: false,
      notOut: true,
      outDay: null,
      teaches: false,
      checks: [false, "mixed", false],
    },
  ],
  [
    "All, then one Item off a whole level",
    [{ all: true }, { item: "v2s1", on: false }],
    one,
    {
      submit: "Request volume 1 and 1 story",
      empty: false,
      notOut: false,
      outDay: null,
      teaches: false,
      checks: [true, "mixed", false],
    },
  ],
  [
    "future Items alone",
    [{ future: true }],
    none,
    {
      submit: "Request new stories",
      empty: false,
      notOut: false,
      outDay: null,
      teaches: true,
      checks: [false, false, false],
    },
  ],
])("sheetFacts: %s", (_, events, counts, expected) => {
  const shape = pickShape(work);
  const picks = events.reduce<Picks>((each, e) => pickReducer(each, e, shape), emptyPicks);
  const facts = sheetFacts(work, picks, ctx, counts);
  expect({
    submit: facts.submit,
    empty: facts.empty,
    notOut: facts.notOut !== null,
    outDay: facts.outDay,
    teaches: facts.teaches,
    checks: facts.levels.map(({ check }) => check),
  }).toEqual(expected);
});

test("each Item is pickable only when nothing names it and it isn't ready to watch", () => {
  const facts = sheetFacts(work, emptyPicks, ctx, none);
  expect(
    facts.levels.map(({ label, pickable, items }) => ({
      label,
      pickable,
      items: items.map(({ key, pickable: can, follow }) => ({ key, can, follow })),
    })),
  ).toEqual([
    {
      label: "Volume 1",
      pickable: true,
      items: [
        { key: "v1s1", can: false, follow: null },
        { key: "v1s2", can: true, follow: null },
      ],
    },
    {
      label: "Volume 2",
      pickable: true,
      items: [
        { key: "v2s1", can: true, follow: null },
        { key: "v2s2", can: true, follow: null },
      ],
    },
    { label: "Extras", pickable: false, items: [{ key: "x1", can: false, follow: "noor" }] },
  ]);
});
