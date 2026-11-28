import { Link } from "@tanstack/react-router";
import type { Dispatch, SetStateAction } from "react";

import type { RequestsDetail, RequestsPickKeys, WorksContentType } from "../api/gen/model";
import { useListRootsSuspense } from "../api/gen/query/roots/roots";
import { useListProfilesSuspense } from "../api/gen/query/targets/targets";
import { Checkbox } from "../ui/checkbox";
import { Fact, Facts } from "../ui/facts";
import { Select } from "../ui/select";
import { SignalLine } from "../ui/signal-line";
import { Switch } from "../ui/switch";
// oxlint-disable-next-line import/max-dependencies -- the fields read the type's Profiles and roots and draw each control
import { monitorNewLabel } from "../works/monitoring/labels";
import { ProfilePicker } from "../works/profile-picker";

/** What the Admin removed from the Request's picks, by key. */
type Removed = {
  readonly levels: ReadonlySet<string>;
  readonly items: ReadonlySet<string>;
};

type Placement = {
  readonly profileId: string | null;
  readonly rootId: string | null;
};

export type ApprovalChoices = {
  readonly removed: Removed;
  readonly future: boolean;
  readonly placement: Placement;
};

export const startChoices = (detail: RequestsDetail): ApprovalChoices => ({
  removed: { levels: new Set(), items: new Set() },
  future: detail.future,
  placement: detail.work ?? detail.defaults,
});

/** The picks to keep, or null while the Admin removed none. */
export function keptPicks(detail: RequestsDetail, removed: Removed): RequestsPickKeys | null {
  if (removed.levels.size === 0 && removed.items.size === 0) {
    return null;
  }
  return {
    levels: detail.picks.levels.flatMap(({ key }) => (removed.levels.has(key) ? [] : [key])),
    items: detail.picks.items.flatMap(({ key }) => (removed.items.has(key) ? [] : [key])),
  };
}

export const keptNone = (picks: RequestsPickKeys | null): boolean =>
  picks !== null && picks.levels.length + picks.items.length === 0;

export const useProfileName = (profileId: string | null): string | undefined =>
  useListProfilesSuspense().data.profiles.find(({ id }) => id === profileId)?.name;

function toggled(keys: ReadonlySet<string>, key: string, keep: boolean): ReadonlySet<string> {
  const next = new Set(keys);
  if (keep) {
    next.delete(key);
  } else {
    next.add(key);
  }
  return next;
}

type Choose = (next: Partial<ApprovalChoices>) => void;

function PickBoxes({
  detail,
  removed,
  choose,
}: {
  detail: RequestsDetail;
  removed: Removed;
  choose: Choose;
}) {
  const { levels, items } = detail.picks;
  if (levels.length + items.length === 0) {
    return null;
  }
  return (
    <fieldset className="flex flex-col">
      <legend className="mb-1.5 text-body font-semibold text-ink-2 in-data-[density=touch]:text-body-touch">
        Picks
      </legend>
      {levels.map(({ key, label }) => (
        <Checkbox
          key={`level/${key}`}
          label={label}
          checked={!removed.levels.has(key)}
          onCheckedChange={(keep) => {
            choose({
              removed: {
                ...removed,
                levels: toggled(removed.levels, key, keep),
              },
            });
          }}
        />
      ))}
      {items.map(({ key, label, in: level }) => (
        <Checkbox
          key={`item/${key}`}
          label={level === null ? label : `${level.label} · ${label}`}
          checked={!removed.items.has(key)}
          onCheckedChange={(keep) => {
            choose({
              removed: { ...removed, items: toggled(removed.items, key, keep) },
            });
          }}
        />
      ))}
    </fieldset>
  );
}

function NewWorkFields({
  type,
  placement,
  choose,
}: {
  type: WorksContentType;
  placement: Placement;
  choose: Choose;
}) {
  const profiles = useListProfilesSuspense().data.profiles.filter(
    (profile) => profile.contentType === type.id,
  );
  const roots = useListRootsSuspense().data.roots.filter((root) => root.contentType === type.id);
  return (
    <>
      <ProfilePicker
        profiles={profiles}
        value={placement.profileId ?? ""}
        onValueChange={(profileId) => {
          choose({ placement: { ...placement, profileId } });
        }}
      />
      {roots.length >= 2 && (
        <Select
          label="Library root"
          options={roots.map((root) => ({ value: root.id, label: root.path }))}
          value={placement.rootId ?? ""}
          onValueChange={(rootId) => {
            choose({ placement: { ...placement, rootId } });
          }}
        />
      )}
    </>
  );
}

function PlacedFacts({
  type,
  workId,
  placement,
}: {
  type: WorksContentType;
  workId: string;
  placement: Placement;
}) {
  const profile = useProfileName(placement.profileId);
  const root = useListRootsSuspense().data.roots.find(({ id }) => id === placement.rootId);
  return (
    <div className="flex flex-col gap-2">
      <Facts look="well">
        <Fact label="Profile">{profile ?? "None"}</Fact>
        <Fact label="Library root">{root?.path ?? "None"}</Fact>
      </Facts>
      <Link
        to="/works/$workId"
        params={{ workId }}
        className="text-meta font-semibold text-ink-1 underline underline-offset-4"
      >
        Change them on the {type.work.one.toLowerCase()} page
      </Link>
    </div>
  );
}

/** The picks, the new-Items switch, and the Profile and root: chosen for a new Work, shown for one in the library. */
export function ApprovalFields({
  detail,
  type,
  choices,
  onChange,
}: {
  detail: RequestsDetail;
  type: WorksContentType;
  choices: ApprovalChoices;
  onChange: Dispatch<SetStateAction<ApprovalChoices>>;
}) {
  const choose: Choose = (next) => {
    onChange((current) => ({ ...current, ...next }));
  };
  return (
    <>
      <PickBoxes detail={detail} removed={choices.removed} choose={choose} />
      {keptNone(keptPicks(detail, choices.removed)) && (
        <SignalLine tone="warn">Keep at least one pick, or deny the Request.</SignalLine>
      )}
      {type.items === "many" && (
        <Switch
          label={monitorNewLabel(type)}
          checked={choices.future}
          onCheckedChange={(future) => {
            choose({ future });
          }}
        />
      )}
      {detail.inLibrary && detail.workId !== null ? (
        <PlacedFacts type={type} workId={detail.workId} placement={choices.placement} />
      ) : (
        <NewWorkFields type={type} placement={choices.placement} choose={choose} />
      )}
    </>
  );
}
