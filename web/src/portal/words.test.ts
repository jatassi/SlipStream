import { expect, test } from "vitest";

import type { RequestsLevelStage, RequestsMemberRequest, RequestsReady } from "../api/gen/model";
import { anthologies } from "../test/anthology";
import { cinema } from "../test/library";
import { type Picked, memberPicksWords, readyWords, requestFactsWords, submitWords } from "./words";

const volumes = (...numbers: number[]) =>
  numbers.map((number) => ({ key: `v${number}`, label: `Volume ${number}`, number }));

test.each<[string, RequestsReady, string]>([
  [
    "one level",
    { levels: volumes(2), items: 0, playable: 0, released: 0 },
    "Volume 2 ready to watch",
  ],
  [
    "a run of two",
    { levels: volumes(1, 2), items: 0, playable: 0, released: 0 },
    "Volumes 1 and 2 ready to watch",
  ],
  [
    "a run of three",
    { levels: volumes(3, 1, 2), items: 0, playable: 0, released: 0 },
    "Volumes 1 to 3 ready to watch",
  ],
  [
    "a run and one apart",
    { levels: volumes(1, 2, 3, 5), items: 0, playable: 0, released: 0 },
    "Volumes 1 to 3 and 5 ready to watch",
  ],
  ["Items alone", { levels: [], items: 8, playable: 0, released: 0 }, "8 stories ready to watch"],
  [
    "levels and Items",
    { levels: volumes(1), items: 1, playable: 0, released: 0 },
    "Volume 1 and 1 story ready to watch",
  ],
  [
    "a named level",
    { levels: [{ key: "x", label: "Extras", number: 0 }], items: 0, playable: 0, released: 0 },
    "Extras ready to watch",
  ],
])("readyWords: %s", (_, ready, words) => {
  expect(readyWords(ready, anthologies)).toBe(words);
});

const pick = (label: string) => ({ key: label, label });

test.each<[string, Pick<RequestsMemberRequest, "picks" | "future">, string]>([
  [
    "a run of levels and future Items",
    { picks: { levels: [1, 2, 3].map((n) => pick(`Volume ${n}`)), items: [] }, future: true },
    "Volumes 1 to 3 and new stories",
  ],
  [
    "Items of one level",
    {
      picks: {
        levels: [],
        items: ["a", "b", "c"].map((key) => ({ key, label: key, in: pick("Volume 4") })),
      },
      future: false,
    },
    "3 stories of volume 4",
  ],
  ["future Items alone", { picks: { levels: [], items: [] }, future: true }, "New stories"],
])("memberPicksWords: %s", (_, request, words) => {
  expect(memberPicksWords(request, anthologies)).toBe(words);
});

test("memberPicksWords names a whole Work of one Item by its noun", () => {
  expect(memberPicksWords({ picks: { levels: [], items: [] }, future: false }, cinema)).toBe(
    cinema.work.one,
  );
});

const stage = (number: number, of: RequestsLevelStage["stage"]): RequestsLevelStage => ({
  key: `v${number}`,
  label: `Volume ${number}`,
  stage: of,
  progress: null,
});

const volumesPicked = (...numbers: number[]) => ({
  picks: { levels: numbers.map((n) => pick(`Volume ${n}`)), items: [] },
  future: false,
});

test.each<[string, Pick<RequestsMemberRequest, "picks" | "future" | "levels">, string]>([
  [
    "levels at one stage say only what was picked",
    { ...volumesPicked(1, 2), levels: [stage(1, "pending"), stage(2, "pending")] },
    "Volumes 1 and 2",
  ],
  [
    "approved and searching are one stage",
    { ...volumesPicked(1, 2), levels: [stage(1, "approved"), stage(2, "searching")] },
    "Volumes 1 and 2",
  ],
  [
    "levels at different stages add each stage, levels at one stage together",
    {
      ...volumesPicked(1, 2, 3),
      levels: [stage(1, "available"), stage(2, "available"), stage(3, "downloading")],
    },
    "Volumes 1 to 3 · Volumes 1 and 2 ready to watch, volume 3 downloading",
  ],
])("requestFactsWords: %s", (_, request, words) => {
  expect(requestFactsWords(request, anthologies)).toBe(words);
});

test.each<[string, Picked, boolean, string]>([
  ["one level", { levels: ["Volume 3"], items: 0, future: false }, false, "Request volume 3"],
  [
    "two levels",
    { levels: ["Volume 1", "Volume 2"], items: 0, future: false },
    false,
    "Request 2 volumes",
  ],
  ["Items", { levels: [], items: 4, future: false }, false, "Request 4 stories"],
  [
    "levels and Items",
    { levels: ["Volume 1", "Volume 2"], items: 3, future: false },
    false,
    "Request 2 volumes and 3 stories",
  ],
  [
    "a level and future",
    { levels: ["Volume 3"], items: 0, future: true },
    false,
    "Request volume 3 and new stories",
  ],
  ["future alone", { levels: [], items: 0, future: true }, false, "Request new stories"],
  ["nothing", { levels: [], items: 0, future: false }, false, "Pick a volume or story"],
  [
    "not out yet",
    { levels: ["Volume 4"], items: 0, future: false },
    true,
    "Request volume 4 for when it's out",
  ],
])("submitWords: %s", (_, picked, notOut, words) => {
  expect(submitWords(picked, anthologies, notOut)).toBe(words);
});

test.each([
  [false, "Request"],
  [true, "Request for when it's out"],
])("submitWords for a Work of one Item, not out %s", (notOut, words) => {
  expect(submitWords({ levels: [], items: 0, future: false }, cinema, notOut)).toBe(words);
});
