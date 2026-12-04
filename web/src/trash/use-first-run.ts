import { useState } from "react";

import type { FirstRunInputBody, FirstRunInputBodyFileNames, TrashOffered } from "../api/gen/model";
import {
  useListProfilesSuspense,
  useListQualitiesSuspense,
  useListTargetsSuspense,
} from "../api/gen/query/targets/targets";
import { saveTrashFirstRun } from "../api/gen/query/trash/trash";
import { useListContentTypesSuspense } from "../api/gen/query/works/works";
import { useAttempt } from "../targets/attempt";
import { useImpactSheet } from "../targets/impact-sheet";
import { offeredIn, useQualityProfiles } from "./api";
import { type Choice, type Row, adding, firstChoice, namesOf, starterOf } from "./first-run";
import { type TrashApp, nameProblems, offeredSentence, trashApps } from "./words";

export type FileNames = "slipstream" | FirstRunInputBodyFileNames;

/** Each enabled kind of media that reads TRaSH Guides, with its default Profile and offered quality profiles. */
function useRows(): { rows: Row[]; date: string | undefined } {
  const types = useListContentTypesSuspense().data.contentTypes.flatMap((type) => {
    const app = trashApps[type.id];
    return type.enabled && app !== undefined ? [{ type, app }] : [];
  });
  const lists = useQualityProfiles(types.map(({ app }): TrashApp => app));
  const { profiles } = useListProfilesSuspense().data;
  return {
    rows: types.map(({ type }, at) => ({
      type,
      profile: profiles.find((profile) => profile.contentType === type.id && profile.default),
      offered: lists[at] === undefined ? [] : offeredIn(lists[at]),
    })),
    date: lists[0]?.date,
  };
}

/** Quality names, resolutions, and an offered quality profile's plain sentence. */
export function useQualities() {
  const { qualities } = useListQualitiesSuspense().data;
  const find = (key: string) => qualities.find((one) => one.key === key);
  const quality = (key: string) => find(key)?.name ?? key;
  return {
    quality,
    resolutionOf: (key: string) => find(key)?.resolution ?? null,
    sentence: (offered: TrashOffered) =>
      offeredSentence(
        offered,
        qualities.map((one) => one.key),
        quality,
      ),
  };
}

const bodyOf = (
  rows: readonly Row[],
  choices: readonly Choice[],
  names: readonly (string | undefined)[],
  fileNames: FileNames,
): FirstRunInputBody => ({
  rows: rows.map((row, at) => ({
    contentType: row.type.id,
    qualityProfile: adding(row, choices[at])?.trashId ?? "",
    ...(names[at] !== undefined && { name: names[at].trim() }),
  })),
  ...(fileNames !== "slipstream" && { fileNames }),
});

/**
 * First-run setup's TRaSH Guides step: each row's choice and worked-out
 * name, the file names, and Continue, which saves them as one change
 * through the Impact sheet, or completes the step when nothing changes.
 */
export function useFirstRun(complete: () => Promise<void>) {
  const { rows, date } = useRows();
  const { profiles } = useListProfilesSuspense().data;
  const { targets } = useListTargetsSuspense().data;
  const { quality, resolutionOf, sentence } = useQualities();
  const [choices, setChoices] = useState<Choice[]>(() => rows.map((row) => firstChoice(row)));
  const [fileNames, setFileNames] = useState<FileNames>("slipstream");
  const { names, kept } = namesOf(rows, choices, profiles, targets, resolutionOf);
  const problems = nameProblems(names, kept);
  const impact = useImpactSheet();
  const go = useAttempt(async () => {
    if (problems.some((problem) => problem !== undefined)) {
      throw new Error("Give each new Target a name no other Target has.");
    }
    if (names.every((name) => name === undefined) && fileNames === "slipstream") {
      await complete();
      return;
    }
    const body = bodyOf(rows, choices, names, fileNames);
    await impact.save({
      title: "Start from TRaSH Guides",
      action: "Continue",
      run: (changing) => saveTrashFirstRun(body, changing),
      done: complete,
    });
  });
  return {
    rows,
    date,
    choices,
    choose: (at: number, choice: Choice) => {
      setChoices(choices.map((one, i) => (i === at ? choice : one)));
    },
    fileNames,
    setFileNames,
    names,
    problems,
    starter: starterOf(rows, targets)?.name,
    quality,
    sentence,
    go,
    sheet: impact.sheet,
  };
}
