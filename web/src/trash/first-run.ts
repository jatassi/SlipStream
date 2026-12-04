import type {
  TargetsProfile,
  TargetsTarget,
  TrashOffered,
  WorksContentType,
} from "../api/gen/model";
import type { Offered } from "./api";
import { targetName } from "./words";

/** A row's choice of keeping the starter Target instead of a quality profile. */
export const keep = "keep";

/** One enabled kind of media that reads TRaSH Guides in first-run setup. */
export type Row = {
  readonly type: WorksContentType;
  readonly profile: TargetsProfile | undefined;
  readonly offered: readonly Offered[];
};

/** A quality profile by trash_id, or keep, and the name typed over the one worked out. */
export type Choice = { readonly pick: string; readonly name: string | undefined };

/** The quality profile a row adds, unless it keeps the starter Target or its pick is already a Target. */
export const adding = (row: Row, choice: Choice | undefined): TrashOffered | undefined => {
  const offered = row.offered.find((one) => one.trashId === choice?.pick);
  return offered?.tracked === null ? offered : undefined;
};

/** The quality profile already a Target, else the recommended one, else keep. */
export const firstChoice = (row: Row): Choice => ({
  pick:
    (row.offered.find((one) => one.tracked !== null) ?? row.offered.find((one) => one.recommended))
      ?.trashId ?? keep,
  name: undefined,
});

/** The starter Target: the one every row's default Profile holds. */
export const starterOf = (rows: readonly Row[], targets: readonly TargetsTarget[]) =>
  targets.find((target) =>
    rows.every(
      (row) => row.profile?.targets.some((entry) => entry.targetId === target.id) === true,
    ),
  );

/** The names of the Targets that stay: all but the starter when every Profile holding it is replaced. */
function keptNames(
  rows: readonly Row[],
  choices: readonly Choice[],
  profiles: readonly TargetsProfile[],
  targets: readonly TargetsTarget[],
): string[] {
  const starter = starterOf(rows, targets);
  const replaced = new Set(
    rows.flatMap((row, at) =>
      adding(row, choices[at]) !== undefined && row.profile !== undefined ? [row.profile.id] : [],
    ),
  );
  const gone =
    replaced.size > 0 &&
    profiles
      .filter((profile) => profile.targets.some((entry) => entry.targetId === starter?.id))
      .every((profile) => replaced.has(profile.id));
  return targets
    .filter((target) => !gone || target.id !== starter?.id)
    .map((target) => target.name);
}

/**
 * Every row's name as if the starter Target were already gone from each
 * default Profile a row replaces, undefined for a row that adds nothing,
 * and the names of the Targets that stay.
 */
export function namesOf(
  rows: readonly Row[],
  choices: readonly Choice[],
  profiles: readonly TargetsProfile[],
  targets: readonly TargetsTarget[],
  resolutionOf: (key: string) => string | null,
): { names: (string | undefined)[]; kept: string[] } {
  const kept = keptNames(rows, choices, profiles, targets);
  const taken = [...kept];
  const names: (string | undefined)[] = [];
  for (const [at, row] of rows.entries()) {
    const offered = adding(row, choices[at]);
    const name =
      offered === undefined
        ? undefined
        : (choices[at]?.name ?? targetName(offered, taken, resolutionOf));
    if (name !== undefined) {
      taken.push(name);
    }
    names.push(name);
  }
  return { names, kept };
}
