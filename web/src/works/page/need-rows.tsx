import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";

import type {
  FilesListedFile,
  FilesNotFoundNeed,
  FilesUpgradeNeed,
  SubtitlesSubtitleReport,
  WorksContentType,
} from "../../api/gen/model";
import { useListWorkFilesSuspense } from "../../api/gen/query/files/files";
import { CloseReportDialog } from "../../subtitles/close-report";
import { reasonWords, reportSubject } from "../../subtitles/report-words";
import {
  type SubtitleSubject,
  openSubtitleSearch,
  openSubtitleUpload,
} from "../../subtitles/search-host";
import { useWorkSubtitles } from "../../subtitles/work-api";
import { ManualSearchButton, useStartSearch } from "../../grabs/search";
import { Button } from "../../ui/button";
// oxlint-disable-next-line import/max-dependencies -- Needs you's rows search, upload and close the reports they name
import { Callout } from "../../ui/callout";
import { useClock } from "../../ui/clock";
import { List, ListRow } from "../../ui/list";
import { SignalRow } from "../../ui/signal-row";
import { notFoundWords } from "../../grabs/search-words";
import { useWorkSearching } from "../../grabs/searching-query";
import { type Naming, notFoundSubject, upgradeWords } from "./need-words";
import { nameOf } from "../paths";

export function Upgrades({
  naming,
  needs,
}: {
  naming: Naming;
  needs: readonly FilesUpgradeNeed[];
}) {
  const search = useStartSearch();
  return (
    <List label="Upgrades available">
      {needs.map((need) => (
        <ListRow
          key={`${need.itemIds.join(" ")} ${need.edition}`}
          title={upgradeWords(naming, need)}
          meta="A better release would replace the file."
          trailing={
            <span className="flex gap-2">
              <Button
                size="small"
                busy={search.isPending}
                onClick={() => {
                  search.start(naming.work.id, itemsSearched(naming), {
                    levelIds: [],
                    itemIds: need.itemIds,
                  });
                }}
              >
                Search
              </Button>
              <ManualSearchButton
                workId={naming.work.id}
                scope={{ itemIds: need.itemIds }}
                size="small"
              />
            </span>
          }
        />
      ))}
    </List>
  );
}

const itemsSearched = (naming: Naming) =>
  naming.type.items === "one" ? { name: naming.work.label } : { item: naming.type.item };

/** Missing Items whose group's last search found nothing, with when SlipStream searches them next, as the hero reads that group. */
export function NotFound({
  naming,
  needs,
}: {
  naming: Naming;
  needs: readonly FilesNotFoundNeed[];
}) {
  const search = useStartSearch();
  const clock = useClock();
  const { groups } = useWorkSearching(naming.work.id);
  return (
    <List label="Not found">
      {needs.map((need) => {
        const group = groups.find(({ key }) => key === need.groupKey);
        return (
          <ListRow
            key={`${need.itemIds.join(" ")} ${need.edition}`}
            title={notFoundSubject(naming, need)}
            meta={group === undefined ? undefined : notFoundWords(group, clock)}
            trailing={
              <span className="flex gap-2">
                <Button
                  size="small"
                  busy={search.isPending}
                  onClick={() => {
                    search.start(naming.work.id, itemsSearched(naming), {
                      levelIds: [],
                      itemIds: need.itemIds,
                    });
                  }}
                >
                  Search
                </Button>
                <ManualSearchButton
                  workId={naming.work.id}
                  scope={{ itemIds: need.itemIds }}
                  size="small"
                />
              </span>
            }
          />
        );
      })}
    </List>
  );
}

export function NoRoot({ type }: { type: WorksContentType }) {
  const navigate = useNavigate();
  return (
    <Callout
      tone="warn"
      chip="No root"
      subject={`This ${type.work.one.toLowerCase()} has no library root`}
      action={{
        label: "Open Library roots",
        onClick: () =>
          void navigate({
            to: "/settings/$section",
            params: { section: "library-roots" },
          }),
      }}
    >
      Its downloads wait until it has one. Add a library root, or choose one in Edit.
    </Callout>
  );
}

/** The file as its subtitle rows name it: "the 2160p file". */
const versionOf = (naming: Naming, file: FilesListedFile | undefined) => {
  const fill = file?.fills[0];
  return fill === undefined ? "this file" : `the ${naming.targetName(fill.targetId)} file`;
};

/** A report's stuck file: its subtitles, its listing, and its want the report holds. */
function useStuck(naming: Naming, report: SubtitlesSubtitleReport) {
  const clock = useClock();
  const workId = naming.work.id;
  const { byFile, providers } = useWorkSubtitles(workId);
  const { files } = useListWorkFilesSuspense(workId).data;
  const stuck = report.stuckFile === null ? undefined : byFile.get(report.stuckFile);
  const listed = files.find(({ id }) => id === report.stuckFile);
  const view = stuck?.wants.find((want) => want.report?.id === report.id);
  const verdict = reasonWords(report, view, {
    clock,
    providers,
    noun: naming.type.work.many,
    kind: stuck?.season === null ? "feature" : "episode",
    noAudio: listed?.media?.audio.length === 0,
  });
  const subject: SubtitleSubject | undefined =
    stuck === undefined || view === undefined
      ? undefined
      : {
          workId,
          fileId: stuck.fileId,
          want: view.want,
          wanted: view.wanted,
          fileName: nameOf(stuck.path),
          providers,
        };
  return { verdict, subject, fileLabel: versionOf(naming, listed) };
}

function ReportNeed({ naming, report }: { naming: Naming; report: SubtitlesSubtitleReport }) {
  const [closing, setClosing] = useState(false);
  const { verdict, subject, fileLabel } = useStuck(naming, report);
  return (
    <SignalRow
      signal="warn"
      chip="Subtitles reported"
      subject={reportSubject(report, fileLabel)}
      verdict={verdict}
    >
      <span className="flex flex-wrap gap-2">
        {subject !== undefined && (
          <>
            <Button
              size="small"
              onClick={() => {
                openSubtitleSearch(subject);
              }}
            >
              Manual search
            </Button>
            <Button
              size="small"
              onClick={() => {
                openSubtitleUpload(subject);
              }}
            >
              Upload
            </Button>
          </>
        )}
        <Button
          size="small"
          onClick={() => {
            setClosing(true);
          }}
        >
          Close report
        </Button>
      </span>
      <CloseReportDialog
        report={report}
        workId={naming.work.id}
        open={closing}
        onOpenChange={setClosing}
      />
    </SignalRow>
  );
}

export function ReportNeeds({
  naming,
  reports,
}: {
  naming: Naming;
  reports: readonly SubtitlesSubtitleReport[];
}) {
  return reports.map((report) => <ReportNeed key={report.id} naming={naming} report={report} />);
}
