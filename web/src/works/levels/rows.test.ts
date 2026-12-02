import { expect, test } from "vitest";

import type { TargetsWants, WorksItem, WorksWorkView } from "../../api/gen/model";
import { anthologies, longShelf } from "../../test/anthology";
import { films } from "../../test/profiles";
import { shelfCells } from "../../test/shelf-cells";
import { starter } from "../../test/targets";
import { levelContext, levelsOf } from "./model";
import { levelRows } from "./rows";

const wants: TargetsWants = {
  profileId: films.id,
  profileName: films.name,
  editions: { kind: "any" },
  from: "profile",
};
const context = levelContext({
  type: anthologies,
  profile: films,
  targets: [starter],
  wants,
  cuts: [],
});
const volumeOf = (item: WorksItem) => longShelf.levels.findIndex(({ id }) => id === item.levelId);

const [firstStory] = longShelf.items;
const work: WorksWorkView = {
  ...longShelf,
  items: [
    ...(firstStory === undefined ? [] : [{ ...firstStory, withdrawnAt: "2026-10-01T00:00:00Z" }]),
    ...longShelf.items.slice(1),
  ],
};
const levels = levelsOf(
  context,
  work,
  shelfCells(work, (item) => {
    if (volumeOf(item) !== 0 || item.id === firstStory?.id) {
      return "met";
    }
    return item.position >= 40 ? "unreleased" : "missing";
  }),
);

test("a level's rows are its Items and folds in order, then its withdrawn Items, each with its own key", () => {
  const [first] = levels;
  const rows = first === undefined ? [] : levelRows(first, anthologies.source);
  expect(
    rows.map((row) => (row.kind === "item" && row.view.withdrawn ? "withdrawn" : row.kind)),
  ).toEqual([...Array.from({ length: 38 }, () => "item"), "fold", "withdrawn"]);
  expect(new Set(rows.map((row) => row.key)).size).toBe(rows.length);
});
