import { type Noun, countWords } from "../../format";
import { notMonitored } from "../../ui/state-mark";
import { stateOrder, statusMarks } from "../../ui/state-marks";
import { EpisodeStrip, type StripCell, type StripCopy } from "../../ui/work";
import { lowered } from "../monitoring/labels";
import type { ItemView } from "./model";

const words = [...stateOrder.map((state) => statusMarks[state].word), notMonitored.word];

/** "1 Failed, 3 Missing, 6 Met", the strip's accessible name, in the state order. */
function stripLabel(strip: readonly StripCell[]): string {
  const counted = words.flatMap((word) => {
    const count = strip.filter((cell) => cell.word === word).length;
    return count === 0 ? [] : [`${count} ${word}`];
  });
  return counted.length === 0 ? "Nothing to download" : counted.join(", ");
}

/** A folded run of the strip: "S1E1 to S1E9" and "9 episodes · Met". */
const stripCopy = (item: Noun): StripCopy => ({
  range: (first, last) => `${first.code} to ${last.code}`,
  count: (cells, word) => `${countWords(cells, lowered(item))} · ${word}`,
});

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

/** A level's episode strip, named by what its cells add up to. */
export function LevelStrip({ strip, item }: { strip: readonly StripCell[]; item: Noun }) {
  return <EpisodeStrip groups={[strip]} label={stripLabel(strip)} copy={stripCopy(item)} />;
}
