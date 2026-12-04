import type { ReactElement } from "react";

import { useListContentTypesSuspense } from "../api/gen/query/works/works";
import { useTrackedActions } from "./actions";
import { useAddTarget } from "./add-target";
import { useFileNames } from "./file-names";
import { useReviewSheet } from "./review-sheet";
import { trashApps } from "./words";

/**
 * The TRaSH Guides section's Content Types that read TRaSH Guides, and its
 * dialogs and sheets: Reset and Keep as my own, Add a Target, file names
 * and the review sheet.
 */
export function useSectionDialogs() {
  const all = useListContentTypesSuspense().data.contentTypes;
  const types = all.filter((type) => type.enabled && trashApps[type.id] !== undefined);
  const actions = useTrackedActions();
  const add = useAddTarget(types);
  const fileNames = useFileNames(types);
  const review = useReviewSheet();
  const dialogs: ReactElement = (
    <>
      {actions.dialogs}
      {add.dialog}
      {fileNames.dialog}
      {review.sheet}
    </>
  );
  return {
    types,
    typeName: (id: string) => all.find((type) => type.id === id)?.name ?? id,
    actions,
    add: add.open,
    fileNames: fileNames.open,
    review: review.open,
    dialogs,
  };
}
