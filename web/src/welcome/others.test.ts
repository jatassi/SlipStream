import { expect, test } from "vitest";

import type { RequestsMemberRequest } from "../api/gen/model";
import { othersRequested } from "./others";

const request = (
  id: string,
  work: string,
  madeAt: string,
  over: Partial<RequestsMemberRequest> = {},
): RequestsMemberRequest => ({
  id,
  contentType: "series",
  key: work,
  workId: null,
  label: work,
  poster: null,
  picks: { levels: [], items: [] },
  future: false,
  watchers: 0,
  stage: "pending",
  levels: [],
  delayed: false,
  unreleased: false,
  releaseDay: null,
  gone: false,
  progress: null,
  madeAt: `2026-12-0${madeAt}T12:00:00Z`,
  decidedAt: null,
  availableAt: null,
  requester: "Noor",
  mine: false,
  following: false,
  approval: null,
  deniedBy: null,
  ...over,
});

test.each<[string, RequestsMemberRequest[], string[]]>([
  [
    "a Work requested three times shows once, by its newest Request",
    [request("a", "lantern", "1"), request("b", "lantern", "3"), request("c", "lantern", "2")],
    ["b"],
  ],
  [
    "Works show newest first",
    [request("a", "lantern", "1"), request("b", "meadowlark", "3"), request("c", "lantern", "2")],
    ["b", "c"],
  ],
  [
    "the same key in another type is another Work",
    [request("a", "lantern", "1"), request("b", "lantern", "2", { contentType: "movie" })],
    ["b", "a"],
  ],
  [
    "the caller's own and gone Requests are left out",
    [
      request("a", "lantern", "3", { mine: true }),
      request("b", "meadowlark", "2", { gone: true }),
      request("c", "lantern", "1"),
    ],
    ["c"],
  ],
  [
    "at most 6 Works show, after merging their Requests",
    [
      request("a", "w1", "8"),
      request("b", "w1", "9"),
      ...["w2", "w3", "w4", "w5", "w6", "w7"].map((w, i) => request(w, w, String(7 - i))),
    ],
    ["b", "w2", "w3", "w4", "w5", "w6"],
  ],
])("%s", (_, rows, shown) => {
  expect(othersRequested(rows).map((r) => r.id)).toEqual(shown);
});
