import type {
  RequestsWorkItem,
  RequestsWorkLevel,
  SubtitlesMemberSubtitles,
  WorksContentType,
} from "../../api/gen/model";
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
import { type SubtitlesRead, useEpisodeReports } from "../subtitles/report-button";
import { reportedLine } from "../subtitles/report-words";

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
  reported: string | null,
): { status: CellStatus; word: string; cellWord: string } {
  if (item.playable) {
    const word = reported ?? "Ready to watch";
    return { status: "met", word, cellWord: word };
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

const reportedOf = (subtitles: SubtitlesMemberSubtitles | undefined, key: string) =>
  reportedLine(subtitles?.items.find((item) => item.key === key)?.languages ?? []);

function seasonOf(
  level: RequestsWorkLevel,
  number: number,
  type: WorksContentType,
  today: IsoDay,
  subtitles: SubtitlesMemberSubtitles | undefined,
): SeasonView {
  const rows = level.items.map((item, index) => {
    const { cellWord, ...cell } = cellOf(item, today, reportedOf(subtitles, item.key));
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

/**
 * A many-Item Work's levels, closed, the asides last; no monitor switch,
 * since a Member doesn't monitor. A Ready to watch episode's ⋯ reports its
 * subtitles.
 */
export function Seasons({
  levels,
  type,
  today,
  subtitles,
}: {
  levels: readonly RequestsWorkLevel[];
  type: WorksContentType;
  today: IsoDay;
  subtitles: SubtitlesRead;
}) {
  const reports = useEpisodeReports(subtitles, type);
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
              view={seasonOf(level, index + 1, type, today, subtitles.data)}
              copy={copy}
              rowActions={reports.rowActions}
            />
          ))}
      </div>
      {reports.form}
    </Section>
  );
}
