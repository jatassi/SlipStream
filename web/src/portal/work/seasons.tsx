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

/** An Item as a Member sees it: ready to watch, not in the library, or not out yet with its day. */
function cellOf(item: RequestsWorkItem, today: IsoDay): { status: CellStatus; word: string } {
  if (item.playable) {
    return { status: "met", word: "Ready to watch" };
  }
  if (item.released) {
    return { status: "missing", word: "Not in the library" };
  }
  return {
    status: "unreleased",
    word:
      item.releaseDay === null
        ? "Not out yet"
        : `Out ${outDayWords(isoDay(item.releaseDay), today, "tag")}`,
  };
}

function seasonOf(
  level: RequestsWorkLevel,
  number: number,
  type: WorksContentType,
  today: IsoDay,
): SeasonView {
  const rows: EpisodeRow[] = level.items.map((item, index) => ({
    key: item.key,
    code: String(index + 1),
    title: item.label,
    airs: item.releaseDay === null ? "" : shortDayWords(item.releaseDay),
    monitored: true,
    ...cellOf(item, today),
  }));
  const ready = level.items.filter((item) => item.playable).length;
  return {
    number,
    label: level.label,
    tally: `${ready} of ${countWords(level.items.length, lower(type.item))} ready to watch`,
    monitored: true,
    cells: rows,
    rows,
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
