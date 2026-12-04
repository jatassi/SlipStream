import type { AddTargetInputBody, TrashOffered, WorksContentType } from "../api/gen/model";
import { useListProfilesSuspense } from "../api/gen/query/targets/targets";
import { DraftField } from "../targets/field";
import { Select } from "../ui/select";
import {
  AddFooter,
  type Picks,
  Refused,
  Tracked,
  useNameProblem,
  usePicked,
} from "./add-target-parts";
import { GroupPicks, ProfilePicks } from "./add-target-picks";
import { useQualities } from "./use-first-run";
import type { TrashApp } from "./words";

/** The new Target's choices: its name, optional Custom Formats and the Profiles that download it. */
function Choices({
  offered,
  type,
  picks,
  problem,
  onPicks,
}: {
  offered: TrashOffered;
  type: WorksContentType;
  picks: Picks;
  problem: string | undefined;
  onPicks: (picks: Picks) => void;
}) {
  const { profiles } = useListProfilesSuspense().data;
  return (
    <>
      <Refused offered={offered} />
      <DraftField
        label="Target name"
        value={picks.name}
        error={problem}
        onChange={(name) => {
          onPicks({ ...picks, name });
        }}
      />
      <GroupPicks
        groups={offered.groups}
        picked={picks.groups}
        optional={picks.optional}
        onPicked={(groups) => {
          onPicks({ ...picks, groups });
        }}
        onOptional={(optional) => {
          onPicks({ ...picks, optional });
        }}
      />
      <ProfilePicks
        profiles={profiles.filter((profile) => profile.contentType === type.id)}
        picked={picks.profiles}
        onPicked={(next) => {
          onPicks({ ...picks, profiles: next });
        }}
      />
    </>
  );
}

type FormProps = {
  readonly types: readonly WorksContentType[];
  readonly type: WorksContentType;
  readonly app: TrashApp;
  readonly onType: (type: string) => void;
  readonly onAdd: (body: AddTargetInputBody) => void;
};

/** One Content Type's quality profiles to add, with the picked one's choices. */
export function AddForm({ types, type, app, onType, onAdd }: FormProps) {
  const { options, pick, picked, picks, setPicks, choose } = usePicked(app);
  const { sentence } = useQualities();
  const problem = useNameProblem(picks.name);
  const tracked = picked?.tracked ?? undefined;
  return (
    <div className="flex flex-col gap-4">
      {types.length > 1 && (
        <Select
          label="Kind of media"
          options={types.map((one) => ({ value: one.id, label: one.name }))}
          value={type.id}
          onValueChange={onType}
        />
      )}
      <Select label="Quality profile" options={options} value={pick} onValueChange={choose} />
      {picked !== undefined && <p className="text-muted">{sentence(picked)}</p>}
      {tracked !== undefined && <Tracked target={tracked} />}
      {picked !== undefined && tracked === undefined && (
        <Choices offered={picked} type={type} picks={picks} problem={problem} onPicks={setPicks} />
      )}
      <AddFooter
        disabled={picked === undefined || tracked !== undefined || problem !== undefined}
        onAdd={() => {
          onAdd({
            app,
            qualityProfile: pick,
            name: picks.name.trim(),
            groups: [...picks.groups],
            optional: [...picks.optional],
            profiles: [...picks.profiles],
          });
        }}
      />
    </div>
  );
}
