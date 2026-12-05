import { useQuery } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";

import type { SubtitlesMemberSubtitles, WorksContentType } from "../../api/gen/model";
import {
  getGetMemberSubtitlesQueryKey,
  getMemberSubtitles,
} from "../../api/gen/query/subtitles/subtitles";
import { Button } from "../../ui/button";
import { IconButton } from "../../ui/icon-button";
import { Menu } from "../../ui/menu";
import type { EpisodeRow } from "../../ui/work";
import { ReportDialog, type ReportTarget } from "./report-dialog";
import { reportable } from "./report-form";

/** The Member's subtitles read of a Work, undefined until it answers, and a way to read it again. */
export type SubtitlesRead = {
  contentType: string;
  workKey: string;
  data: SubtitlesMemberSubtitles | undefined;
  reread: () => Promise<unknown>;
};

/** Read only while `held`, since a Work outside the library has no subtitles; the page draws without it until it answers. */
export function useMemberSubtitles(
  contentType: string,
  workKey: string,
  held: boolean,
): SubtitlesRead {
  const query = useQuery({
    queryKey: getGetMemberSubtitlesQueryKey(contentType, workKey),
    queryFn: ({ signal }) => getMemberSubtitles(contentType, workKey, { signal }),
    enabled: held,
  });
  return { contentType, workKey, data: query.data, reread: () => query.refetch() };
}

/**
 * "Report subtitles" on a one-Item Work, opening the report form; none
 * while the Item has no language left to report or reports are off.
 */
export function ReportButton({
  read,
  itemKey,
  noun,
}: {
  read: SubtitlesRead;
  itemKey: string | undefined;
  /** The Content Type's noun for the Item, lower case. */
  noun: string;
}) {
  const [open, setOpen] = useState(false);
  const item =
    read.data === undefined || itemKey === undefined ? null : reportable(read.data, itemKey);
  if (item === null) {
    return null;
  }
  return (
    <>
      <Button
        onClick={() => {
          setOpen(true);
        }}
      >
        Report subtitles
      </Button>
      <ReportDialog
        target={{ contentType: read.contentType, workKey: read.workKey, item, noun, episode: null }}
        open={open}
        onOpenChange={setOpen}
        reread={read.reread}
      />
    </>
  );
}

/**
 * Each episode row's ⋯ holding Report subtitles, drawn only while the episode
 * has a language left to report and reports aren't off, and the one form
 * they open.
 */
export function useEpisodeReports(
  read: SubtitlesRead,
  type: WorksContentType,
): { rowActions: (row: EpisodeRow) => ReactNode; form: ReactNode } {
  const [target, setTarget] = useState<ReportTarget | null>(null);
  const [open, setOpen] = useState(false);
  const noun = type.item.one.toLowerCase();
  const rowActions = (row: EpisodeRow) => {
    const item = read.data === undefined ? null : reportable(read.data, row.key);
    if (item === null) {
      return null;
    }
    const name = `More for ${noun} ${row.code}`;
    const report = () => {
      setTarget({
        contentType: read.contentType,
        workKey: read.workKey,
        item,
        noun,
        episode: `${type.item.one} ${row.code} · ${row.title}`,
      });
      setOpen(true);
    };
    return (
      <Menu
        label={name}
        trigger={<IconButton icon="more" label={name} />}
        items={[{ label: "Report subtitles", onSelect: report }]}
      />
    );
  };
  const form = target && (
    <ReportDialog
      key={target.item.key}
      target={target}
      open={open}
      onOpenChange={setOpen}
      reread={read.reread}
    />
  );
  return { rowActions, form };
}
