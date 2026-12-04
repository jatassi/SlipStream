/** What the request sheet has picked: whole levels, Items on their own, and future Items. */
export type Picks = {
  readonly levels: ReadonlySet<string>;
  readonly items: ReadonlySet<string>;
  readonly future: boolean;
};

export type PickEvent =
  | { level: string; on: boolean }
  | { item: string; on: boolean }
  | { all: boolean }
  | { future: boolean };

/** The pickable Items of each level, and the levels All picks. */
export type PickShape = {
  readonly levels: ReadonlyMap<string, readonly string[]>;
  readonly main: readonly string[];
};

export const emptyPicks: Picks = { levels: new Set(), items: new Set(), future: false };

const without = (set: ReadonlySet<string>, gone: readonly string[]) =>
  new Set([...set].filter((key) => !gone.includes(key)));

const levelOf = (item: string, shape: PickShape) =>
  [...shape.levels].find(([, items]) => items.includes(item));

/**
 * None picks nothing. A level picked whole leaves none of its Items picked on their own, and
 * unpicking one Item of a whole level picks the rest of it on their own.
 */
export function pickReducer(picks: Picks, e: PickEvent, shape: PickShape): Picks {
  if ("future" in e) {
    return { ...picks, future: e.future };
  }
  if ("all" in e) {
    const levels = e.all ? shape.main : [];
    const inLevels = levels.flatMap((level) => shape.levels.get(level) ?? []);
    return {
      ...picks,
      levels: new Set(levels),
      items: e.all ? without(picks.items, inLevels) : new Set(),
    };
  }
  if ("level" in e) {
    const items = without(picks.items, shape.levels.get(e.level) ?? []);
    const levels = new Set(picks.levels);
    if (e.on) {
      levels.add(e.level);
    } else {
      levels.delete(e.level);
    }
    return { ...picks, levels, items };
  }
  const level = levelOf(e.item, shape);
  if (e.on) {
    return { ...picks, items: new Set([...picks.items, e.item]) };
  }
  if (level !== undefined && picks.levels.has(level[0])) {
    const [key, items] = level;
    return {
      ...picks,
      levels: without(picks.levels, [key]),
      items: new Set([...picks.items, ...items.filter((item) => item !== e.item)]),
    };
  }
  return { ...picks, items: without(picks.items, [e.item]) };
}
