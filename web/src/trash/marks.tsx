import type { TrashMark } from "../api/gen/model";
import { useListNamingSuspense } from "../api/gen/query/naming/naming";
import { useListQualitiesSuspense } from "../api/gen/query/targets/targets";
import { useListTrashTrackingSuspense } from "../api/gen/query/trash/trash";
import { Button } from "../ui/button";
import { Chip } from "../ui/chip";
import { SignalLine } from "../ui/signal-line";
import { useTrackedActions } from "./actions";
import { type FieldContext, changedWords, conflictSetWords } from "./words";

/** Every tracked thing, as GET /trash-guides/tracking lists it. */
export const useMarks = (): readonly TrashMark[] => useListTrashTrackingSuspense().data.tracking;

/** A tracked thing's name: a template's is its naming setting's label, such as Movie file. */
export function useMarkName(): (mark: TrashMark) => string {
  const naming = useListNamingSuspense().data.contentTypes;
  return ({ kind, name, contentType }) =>
    kind === "naming"
      ? (naming
          .find((type) => type.contentType === contentType)
          ?.settings.find((setting) => setting.key === `${contentType ?? ""}.naming.${name}`)
          ?.label ?? name)
      : name;
}

/** The words for a tracked thing's fields: quality names, and its app's Custom Formats by trash_id. */
export function useFieldContext(app: TrashMark["app"]): FieldContext {
  const { qualities } = useListQualitiesSuspense().data;
  const marks = useMarks();
  return {
    quality: (key) => qualities.find((one) => one.key === key)?.name ?? key,
    format: (trashId) =>
      marks.find((mark) => mark.kind === "format" && mark.app === app && mark.trashId === trashId)
        ?.name ?? trashId,
  };
}

/** "From TRaSH Guides" beside a tracked thing's name, and "Changed here" once the Admin edited it. */
export function TrashChips({ mark }: { mark: TrashMark }) {
  return (
    <>
      <Chip>From TRaSH Guides</Chip>
      {mark.changedHere.length > 0 && <Chip look="outline">Changed here</Chip>}
    </>
  );
}

/**
 * Over a tracked Custom Format's or Target's editor: where it came from,
 * the fields changed here, a Target's conflict sets, and Reset to TRaSH
 * Guides and Keep as my own.
 */
export function TrashLine({ mark }: { mark: TrashMark }) {
  const context = useFieldContext(mark.app);
  const { reset, own, dialogs } = useTrackedActions();
  return (
    <div className="flex flex-col items-start gap-2">
      <p className="flex flex-wrap items-center gap-2 text-muted">
        <Chip>From TRaSH Guides</Chip>
        {mark.changedHere.length > 0 && changedWords(mark.changedHere, context)}
      </p>
      {mark.conflictSets.map((set) => (
        <SignalLine key={set?.join("\n")} tone="warn">
          {conflictSetWords(set ?? [])}
        </SignalLine>
      ))}
      <div className="flex flex-wrap gap-2">
        {mark.changedHere.length > 0 && (
          <Button
            size="small"
            onClick={() => {
              reset(mark);
            }}
          >
            Reset to TRaSH Guides…
          </Button>
        )}
        <Button
          size="small"
          look="ghost"
          onClick={() => {
            own(mark);
          }}
        >
          Keep as my own
        </Button>
      </div>
      {dialogs}
    </div>
  );
}
