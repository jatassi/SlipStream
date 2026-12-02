import { notMonitored } from "../../ui/state-mark";
import { statusMarks } from "../../ui/state-marks";
import type { StripCell } from "../../ui/work";
import type { ItemView } from "./model";

/** An Item's cell, off when nobody monitors it or it has nothing to download. */
export function stripCellOf(view: ItemView): StripCell {
  const shown = view.quiet || view.status === null ? undefined : view.status;
  return {
    key: view.item.id,
    code: view.code,
    title: view.item.label,
    status: view.status ?? "missing",
    word: shown === undefined ? notMonitored.word : statusMarks[shown].word,
    monitored: shown !== undefined,
  };
}
