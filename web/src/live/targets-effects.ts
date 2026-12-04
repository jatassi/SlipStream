import { getListWorkFilesQueryKey } from "../api/gen/query/files/files";
import { getListCustomFormatsQueryKey } from "../api/gen/query/formats/formats";
import {
  getListCutsQueryKey,
  getListProfilesQueryKey,
  getListTargetsQueryKey,
} from "../api/gen/query/targets/targets";
import { getGetWorkQueryKey } from "../api/gen/query/works/works";
import { everyPath } from "./refresh";
import { queueRows, wholeLibrary } from "./rows";
import type { LiveEffects } from "./types";

const everyWorksCells = everyPath(/^\/api\/v1\/works\/[^/]+\/cells$/u);
const everyTarget = everyPath(/^\/api\/v1\/targets\/[^/]+$/u);
const everyProfile = everyPath(/^\/api\/v1\/profiles\/[^/]+$/u);
const everyFormat = everyPath(/^\/api\/v1\/custom-formats\/(?!schema$)[^/]+$/u);
const everyWorksWants = everyPath(/^\/api\/v1\/works\/[^/]+\/wants$/u);
const everyTrash = everyPath(/^\/api\/v1\/trash-guides(?:\/|$)/u);

// Past this many Works a change reads the whole Library once instead of row by row.
const widestSplice = 1000;

/**
 * A change to Targets, Profiles, cuts or Custom Formats. The Works it names may have a new
 * Profile and files that fill other cells, or none. What follows TRaSH Guides reads its
 * "Changed here" fields from them, and every TRaSH Guides save is such a change. A check, a download or a
 * settings change reads the section again.
 */
export const targetsEffects = {
  "targets.changed": ({ workIds }, { queryClient, refresh }) => {
    if (workIds.length > widestSplice) {
      refresh(wholeLibrary);
    } else {
      queueRows(queryClient, workIds);
    }
    for (const workId of workIds) {
      refresh({ queryKey: getGetWorkQueryKey(workId) });
      refresh({ queryKey: getListWorkFilesQueryKey(workId) });
    }
    refresh({ queryKey: getListTargetsQueryKey() });
    refresh(everyTarget);
    refresh({ queryKey: getListProfilesQueryKey() });
    refresh(everyProfile);
    refresh({ queryKey: getListCutsQueryKey() });
    refresh({ queryKey: getListCustomFormatsQueryKey() });
    refresh(everyFormat);
    refresh(everyWorksWants);
    refresh(everyWorksCells);
    refresh(everyTrash);
  },
  "trash.changed": (_data, { refresh }) => {
    refresh(everyTrash);
  },
} satisfies Pick<LiveEffects, "targets.changed" | "trash.changed">;
