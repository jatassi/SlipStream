import type { RequestsWorkItem, RequestsWorkLevel, WorksContentType } from "../../api/gen/model";
import { countWords } from "../../format";
import { type IsoDay, isoDay, outDayWords, shortDayWords } from "../../format/days";
import { Section } from "../../ui/section";
import {
  type CellStatus,
  type EpisodeRow,
  SeasonSection,
  type SeasonCopy,
  type SeasonView,
} from "../../ui/work";

const lower = ({ one, many }: { one: string; many: string }) => ({
  one: one.toLowerCase(),
  many: many.toLowerCase(),
});

/**
 * An Item as a Member sees it: ready to watch, not in the library, or not out
 * yet. A strip cell's word adds the day it comes out, which a row shows in its
 * own column.
 */
function cellOf(
  item: RequestsWorkItem,
  today: IsoDay,
): { status: CellStatus; word: string; cellWord: string } {
  if (item.playable) {
    return { status: "met", word: "Ready to watch", cellWord: "Ready to watch" };
  }
  if (item.released) {
    return { status: "missing", word: "Not in the library", cellWord: "Not in the library" };
  }
  return {
    status: "unreleased",
    word: "Not out yet",
    cellWord:
      item.releaseDay === null
        ? "Not out yet"
        : `Not out yet · ${outDayWords(isoDay(item.releaseDay), today, "tag")}`,
  };
}

/** How much of a level is ready to watch, counting only what is out, then what isn't out yet. */
function tallyOf(items: readonly RequestsWorkItem[], type: WorksContentType): string {
  const nouns = lower(type.item);
  const released = items.filter((item) => item.released).length;
  const ready = items.filter((item) => item.playable).length;
  const ahead = items.length - released;
  return [
    ...(released === 0 ? [] : [`${ready} of ${countWords(released, nouns)} ready to watch`]),
    ...(ahead === 0 ? [] : [`${countWords(ahead, nouns)} not out yet`]),
  ].join(" · ");
}

function seasonOf(
  level: RequestsWorkLevel,
  number: number,
  type: WorksContentType,
  today: IsoDay,
): SeasonView {
  const rows = level.items.map((item, index) => {
    const { cellWord, ...cell } = cellOf(item, today);
    const row: EpisodeRow = {
      key: item.key,
      code: String(index + 1),
      title: item.label,
      airs: item.releaseDay === null ? "" : shortDayWords(item.releaseDay),
      monitored: true,
      ...cell,
    };
    return { row, cell: { ...row, word: cellWord } };
  });
  return {
    number,
    label: level.label,
    tally: tallyOf(level.items, type),
    monitored: true,
    cells: rows.map(({ cell }) => cell),
    rows: rows.map(({ row }) => row),
  };
}

/** A many-Item Work's levels, closed, the asides last; no monitor switch, since a Member doesn't monitor. */
export function Seasons({
  levels,
  type,
  today,
}: {
  levels: readonly RequestsWorkLevel[];
  type: WorksContentType;
  today: IsoDay;
}) {
  const [top] = type.levels;
  if (top === undefined || levels.length === 0) {
    return null;
  }
  const copy: SeasonCopy = {
    monitor: (season) => season.label,
    strip: {
      range: (first, last) => `${type.item.many} ${first.code} to ${last.code}`,
      count: (cells, word) => `${countWords(cells, lower(type.item))} · ${word}`,
    },
  };
  return (
    <Section title={top.many}>
      <div className="flex flex-col gap-3">
        {levels
          .toSorted((a, b) => Number(a.aside) - Number(b.aside))
          .map((level, index) => (
            <SeasonSection
              key={level.key}
              view={seasonOf(level, index + 1, type, today)}
              copy={copy}
            />
          ))}
      </div>
    </Section>
  );
}
