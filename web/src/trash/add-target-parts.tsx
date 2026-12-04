import { Link } from "@tanstack/react-router";
import { useState } from "react";

import type { TrashOffered } from "../api/gen/model";
import { useListTargetsSuspense } from "../api/gen/query/targets/targets";
import { Button } from "../ui/button";
import { DialogClose } from "../ui/dialog";
import { offeredIn, useQualityProfiles } from "./api";
import { useQualities } from "./use-first-run";
import { type TrashApp, leftOutWords, nameProblems, unrefusedWords } from "./words";

export type Picks = {
  readonly groups: ReadonlySet<string>;
  readonly optional: ReadonlySet<string>;
  readonly profiles: ReadonlySet<string>;
  readonly name: string;
};

/** TRaSH Guides' defaults: its default groups and formats ticked, no Profile, the offered name. */
const picksOf = (offered: TrashOffered | undefined): Picks => ({
  groups: new Set(offered?.groups.filter((group) => group.default).map((group) => group.trashId)),
  optional: new Set(
    offered?.groups.flatMap((group) =>
      group.formats
        .filter((format) => !format.required && format.default)
        .map((format) => format.trashId),
    ),
  ),
  profiles: new Set(),
  name: offered?.targetName ?? "",
});

const optionOf = (offered: TrashOffered, group: string) => ({
  value: offered.trashId,
  label: [offered.name, offered.recommended ? "Recommended" : "", group === "Standard" ? "" : group]
    .filter((part) => part !== "")
    .join(" · "),
});

/** The app's quality profiles as select options, the picked one, and its choices, reset to TRaSH Guides' defaults on each pick. */
export function usePicked(app: TrashApp) {
  const [list] = useQualityProfiles([app]);
  const offered = list === undefined ? [] : offeredIn(list);
  const [pick, setPick] = useState(
    () => (offered.find((one) => one.recommended) ?? offered[0])?.trashId ?? "",
  );
  const picked = offered.find((one) => one.trashId === pick);
  const [picks, setPicks] = useState(() => picksOf(picked));
  return {
    options: (list?.groups ?? []).flatMap(({ group, qualityProfiles }) =>
      qualityProfiles.map((one) => optionOf(one, group)),
    ),
    pick,
    picked,
    picks,
    setPicks,
    choose: (next: string) => {
      setPick(next);
      setPicks(picksOf(offered.find((one) => one.trashId === next)));
    },
  };
}

/** Why the new Target's name can't be saved: empty, or another Target's. */
export function useNameProblem(name: string): string | undefined {
  const taken = useListTargetsSuspense().data.targets.map((target) => target.name);
  return nameProblems([name], taken)[0];
}

/** What the quality profile leaves out, and the qualities its tiers can't refuse. */
export function Refused({ offered }: { offered: TrashOffered }) {
  const { quality } = useQualities();
  if (offered.leftOut.length === 0 && offered.unrefused.length === 0) {
    return null;
  }
  return (
    <ul className="flex flex-col gap-1 text-small text-muted">
      {offered.leftOut.length > 0 && <li>{leftOutWords(offered.leftOut)}</li>}
      {offered.unrefused.map((one) => (
        <li key={one.name}>{unrefusedWords(one, quality)}</li>
      ))}
    </ul>
  );
}

export function Tracked({ target }: { target: { id: string; name: string } }) {
  return (
    <p className="text-muted">
      It&apos;s already the Target {target.name}.{" "}
      <Link
        to="/settings/targets/$targetId"
        params={{ targetId: target.id }}
        className="text-text underline"
      >
        Open it
      </Link>
    </p>
  );
}

export function AddFooter({ disabled, onAdd }: { disabled: boolean; onAdd: () => void }) {
  return (
    <div className="flex justify-end gap-2">
      <DialogClose>
        <Button>Cancel</Button>
      </DialogClose>
      <Button look="primary" disabled={disabled} onClick={onAdd}>
        Add
      </Button>
    </div>
  );
}
