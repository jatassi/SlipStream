import type { SubtitlesSubtitleReport } from "../api/gen/model";
import { useGetWorkSuspense, useListContentTypesSuspense } from "../api/gen/query/works/works";
import { problemLabel } from "../portal/subtitles/report-words";
import { Chip } from "../ui/chip";
import { Popover } from "../ui/popover";
import { PlainTime } from "../ui/relative-time";
import { typeOf } from "../works/fields";
import { goneReporter } from "./report-words";

/** The Work a report is on: its label, and its Item's noun in lower case, such as episode. */
export function useReportWork(workId: string) {
  const work = useGetWorkSuspense(workId).data;
  const { contentTypes } = useListContentTypesSuspense().data;
  return {
    label: work.label,
    noun: typeOf(contentTypes, work.contentType).item.one.toLowerCase(),
  };
}

/** The "Reported" tag on a want an open report holds; it opens each reporter's name, problem, note and time. */
export function ReportedTag({
  report,
  workId,
}: {
  report: SubtitlesSubtitleReport;
  workId: string;
}) {
  const { noun } = useReportWork(workId);
  return (
    <Popover
      label="Reporters"
      opensOn="hover"
      trigger={
        <button type="button" className="rounded-pill">
          <Chip look="outline">Reported</Chip>
        </button>
      }
    >
      <ul className="flex flex-col gap-3">
        {report.reporters.map((reporter) => (
          <li key={`${reporter.at} ${reporter.name ?? ""}`} className="flex flex-col gap-0.5">
            <span className="flex flex-wrap items-baseline justify-between gap-x-3">
              <span className="font-title">{reporter.name ?? goneReporter}</span>
              <span className="text-small text-muted">
                <PlainTime at={reporter.at} form="age" />
              </span>
            </span>
            <span>{problemLabel(reporter.problem, noun)}</span>
            {reporter.note !== null && <p className="text-muted">{reporter.note}</p>}
          </li>
        ))}
      </ul>
    </Popover>
  );
}
