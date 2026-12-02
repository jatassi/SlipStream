import { dayWords } from "../../format/days";
import type { EpisodeRow } from "../../ui/work";
import type { Fold } from "./fold";
import type { ItemView, LevelView } from "./model";

/** One row of a level's season: an Item, or a run of unreleased Items folded into one sentence. */
export type LevelRow = EpisodeRow &
  (
    | { readonly kind: "item"; readonly view: ItemView }
    | { readonly kind: "fold"; readonly fold: Fold<ItemView> }
  );

/** "Not monitored", "No longer listed by TVDB", or nothing for a monitored live Item. */
export const quietWords = (view: ItemView, source: string) =>
  view.withdrawn ? `No longer listed by ${source}` : view.quiet ? "Not monitored" : undefined;

function itemRow(view: ItemView, source: string): LevelRow {
  const airs = [view.date === null ? undefined : dayWords(view.date), quietWords(view, source)];
  return {
    kind: "item",
    view,
    key: view.item.id,
    code: view.code,
    title: view.item.label,
    airs: airs.filter((words) => words !== undefined).join(" · "),
    status: view.status ?? "missing",
    word: "",
    monitored: !view.quiet && !view.withdrawn,
  };
}

/** A level's rows: its Items and folds in order, then its withdrawn Items. */
export function levelRows(level: LevelView, source: string): LevelRow[] {
  return [
    ...level.entries.map((entry): LevelRow =>
      entry.kind === "item"
        ? itemRow(entry.item, source)
        : {
            kind: "fold",
            fold: entry.fold,
            key: `${entry.fold.items[0]?.item.id ?? level.id} fold`,
            code: "",
            title: "",
            airs: "",
            status: "unreleased",
            word: entry.fold.words,
            monitored: true,
          },
    ),
    ...level.gone.map((view) => itemRow(view, source)),
  ];
}
