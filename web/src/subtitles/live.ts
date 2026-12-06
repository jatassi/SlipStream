import { getGetCountsQueryKey } from "../api/gen/query/shell/shell";
import { queueRows, wholeLibrary } from "../live/rows";
import type { LiveEffects } from "../live/types";
import {
  everyNodeSettings,
  subtitleAttempt,
  subtitleProviders,
  subtitleSettings,
  workSubtitles,
} from "./keys";

// Past this many Works a change reads the whole Library once instead of row by row.
const widestSplice = 1000;

/**
 * A change to what files want or have, to the Subtitle Providers and their settings, to one
 * subtitle download or upload being checked, or to the stage of a Work's subtitle reports.
 */
export const subtitleEffects = {
  "subtitles.changed": ({ workIds }, { queryClient, refresh }) => {
    if (workIds.length > widestSplice) {
      refresh(wholeLibrary);
    } else {
      queueRows(queryClient, workIds);
    }
    for (const workId of workIds) {
      refresh(workSubtitles(workId));
    }
    refresh(subtitleSettings);
  },
  "subtitles.providers-changed": (_data, { refresh }) => {
    refresh(subtitleProviders);
    refresh(subtitleSettings);
    refresh(everyNodeSettings);
  },
  "subtitles.attempt": ({ fileId, attemptId }, { refresh }) => {
    refresh(subtitleAttempt(fileId, attemptId));
  },
  "subtitles.reports-changed": ({ workIds }, { queryClient, refresh }) => {
    queueRows(queryClient, workIds);
    for (const workId of workIds) {
      refresh(workSubtitles(workId));
    }
    refresh({ queryKey: getGetCountsQueryKey() });
  },
} satisfies Pick<
  LiveEffects,
  | "subtitles.attempt"
  | "subtitles.changed"
  | "subtitles.providers-changed"
  | "subtitles.reports-changed"
>;
