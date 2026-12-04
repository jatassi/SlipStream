import { expect, test } from "vitest";

import type { RequestsFound, RequestsLibraryRow, RequestsStanding } from "../../api/gen/model";
import { sectionsOf } from "./suggestions";

type Availability = RequestsStanding["availability"];

const standing = (availability: Availability): RequestsStanding => ({
  workId: availability === "none" ? null : "w1",
  availability,
  ready: { levels: [], items: 0, playable: 0, released: 0 },
  unreleased: false,
  releaseDay: null,
  request: null,
});

const found = (key: string, availability: Availability): RequestsFound => ({
  contentType: "cinema",
  key,
  label: key,
  overview: "",
  poster: null,
  year: null,
  standing: standing(availability),
});

const shelved = (key: string, availability: Availability): RequestsLibraryRow => ({
  contentType: "cinema",
  key,
  label: key,
  year: null,
  poster: null,
  cuts: [],
  addedAt: "2026-12-01T00:00:00Z",
  standing: standing(availability),
});

test.each<[string, RequestsLibraryRow[], RequestsFound[], string[], string[]]>([
  [
    "the catalog's Work the library also matched is listed once, under Ready to watch",
    [shelved("harbor-lights", "playable")],
    [found("harbor-lights", "playable"), found("harbor-nights", "requested")],
    ["harbor-lights"],
    ["harbor-nights"],
  ],
  [
    "a ready Work only the catalog matched joins Ready to watch",
    [shelved("harbor-lights", "playable")],
    [found("quiet-orchard", "playable"), found("pine-hollow", "none")],
    ["harbor-lights", "quiet-orchard"],
    ["pine-hollow"],
  ],
  [
    "a partly ready Work only the catalog matched joins Ready to watch",
    [],
    [found("lantern-keepers", "partly")],
    ["lantern-keepers"],
    [],
  ],
])("sectionsOf: %s", (_, library, catalog, watch, request) => {
  const sections = sectionsOf(library, catalog);
  expect({
    watch: sections.watch.map(({ key }) => key),
    request: sections.request.map(({ key }) => key),
  }).toEqual({ watch, request });
});
