import type { TargetsProfile, TrashFormatGroup } from "../api/gen/model";
import { Checkbox } from "../ui/checkbox";

/** A set with one value added or taken out. */
export const toggled = (set: ReadonlySet<string>, value: string, on: boolean): Set<string> => {
  const next = new Set(set);
  if (on) {
    next.add(value);
  } else {
    next.delete(value);
  }
  return next;
};

/**
 * The quality profile's optional Custom Format groups, TRaSH Guides'
 * defaults ticked, and inside a ticked group each format TRaSH Guides
 * makes its own choice.
 */
export function GroupPicks({
  groups,
  picked,
  optional,
  onPicked,
  onOptional,
}: {
  groups: readonly TrashFormatGroup[];
  picked: ReadonlySet<string>;
  optional: ReadonlySet<string>;
  onPicked: (next: Set<string>) => void;
  onOptional: (next: Set<string>) => void;
}) {
  if (groups.length === 0) {
    return null;
  }
  return (
    <fieldset className="flex flex-col gap-2">
      <legend className="mb-1 font-strong text-text">Add these Custom Formats too</legend>
      {groups.map((group) => {
        const choices = group.formats.filter((format) => !format.required);
        return (
          <div key={group.trashId} className="flex flex-col gap-1.5">
            <Checkbox
              label={group.name}
              checked={picked.has(group.trashId)}
              onCheckedChange={(on) => {
                onPicked(toggled(picked, group.trashId, on));
              }}
            />
            {picked.has(group.trashId) && choices.length > 0 && (
              <div className="flex flex-col gap-1.5 pl-7">
                {choices.map((format) => (
                  <Checkbox
                    key={format.trashId}
                    label={format.name}
                    checked={optional.has(format.trashId)}
                    onCheckedChange={(on) => {
                      onOptional(toggled(optional, format.trashId, on));
                    }}
                  />
                ))}
              </div>
            )}
          </div>
        );
      })}
    </fieldset>
  );
}

/** The Content Type's Profiles, none ticked: a ticked one downloads the new Target first. */
export function ProfilePicks({
  profiles,
  picked,
  onPicked,
}: {
  profiles: readonly TargetsProfile[];
  picked: ReadonlySet<string>;
  onPicked: (next: Set<string>) => void;
}) {
  return (
    <fieldset className="flex flex-col gap-1.5">
      <legend className="mb-1 font-strong text-text">Download it first in</legend>
      {profiles.map((profile) => (
        <Checkbox
          key={profile.id}
          label={profile.name}
          checked={picked.has(profile.id)}
          onCheckedChange={(on) => {
            onPicked(toggled(picked, profile.id, on));
          }}
        />
      ))}
    </fieldset>
  );
}
