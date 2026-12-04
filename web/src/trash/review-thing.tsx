import type { TrashChoiceChoice, TrashWaitingField, TrashWaitingThing } from "../api/gen/model";
import { Fact, Facts } from "../ui/facts";
import { Segmented } from "../ui/segmented";
import { Term } from "../ui/term";
import { useFieldContext, useMarkName } from "./marks";
import { type FieldContext, fieldWords, removedWords, valueWords } from "./words";

export type Picked = TrashChoiceChoice | "later";

const conflictChoices = [
  { value: "later", label: "Later" },
  { value: "keep", label: "Keep yours" },
  { value: "use", label: "Use TRaSH Guides" },
] as const;

const heldChoices = [
  { value: "later", label: "Later" },
  { value: "apply", label: "Apply" },
  { value: "skip", label: "Skip" },
] as const;

const removedChoices = [
  { value: "later", label: "Later" },
  { value: "delete", label: "Delete" },
  { value: "own", label: "Keep as my own" },
] as const;

const kindWords = { format: "Custom Format ", target: "Target ", naming: "" } as const;

/** A waiting field's key within the sheet's choices: the tracked thing, then the field. */
export const choiceKey = (tracking: string, field: string) => `${tracking}\n${field}`;

function Values({ field, context }: { field: TrashWaitingField; context: FieldContext }) {
  return (
    <Facts look="inline">
      <Fact label="Yours">{valueWords(field.field, field.yours, context)}</Fact>
      <Fact label="TRaSH Guides">{valueWords(field.field, field.theirs, context)}</Fact>
    </Facts>
  );
}

function Field({
  field,
  context,
  picked,
  onPick,
}: {
  field: TrashWaitingField;
  context: FieldContext;
  picked: Picked;
  onPick: (picked: Picked) => void;
}) {
  const words = fieldWords(field.field, context);
  return (
    <li className="flex flex-col items-start gap-2 px-4 py-3">
      <p className="flex flex-wrap items-center gap-2 font-strong text-text">
        {words}
        {field.conflict && <Term id="tracking conflict" />}
      </p>
      <Values field={field} context={context} />
      {field.reason !== undefined && <p className="text-muted">{field.reason}</p>}
      <Segmented<Picked>
        label={words}
        options={field.conflict ? conflictChoices : heldChoices}
        value={picked}
        onValueChange={onPick}
      />
      {picked === "skip" && (
        <p className="text-muted">It stops updating until TRaSH Guides changes it again.</p>
      )}
    </li>
  );
}

/** One tracked thing's waiting changes, each field with yours and TRaSH Guides' value and its choice. */
export function ReviewThing({
  thing: { tracking, fields },
  pickedOf,
  onPick,
}: {
  thing: TrashWaitingThing;
  pickedOf: (field: string) => Picked;
  onPick: (field: string, picked: Picked) => void;
}) {
  const context = useFieldContext(tracking.app);
  const name = useMarkName()(tracking);
  return (
    <section aria-label={name} className="flex flex-col gap-2">
      <h3 className="font-title text-text">
        {kindWords[tracking.kind]}
        {name}
      </h3>
      {tracking.removed ? (
        <div className="flex flex-col items-start gap-2 rounded-card bg-lift-content px-4 py-3">
          <p className="text-text">{removedWords(tracking)}</p>
          <Segmented<Picked>
            label={name}
            options={removedChoices}
            value={pickedOf("")}
            onValueChange={(picked) => {
              onPick("", picked);
            }}
          />
        </div>
      ) : (
        <ul className="divide-y divide-line rounded-card bg-lift-content">
          {fields.map((field) => (
            <Field
              key={field.field}
              field={field}
              context={context}
              picked={pickedOf(field.field)}
              onPick={(picked) => {
                onPick(field.field, picked);
              }}
            />
          ))}
        </ul>
      )}
    </section>
  );
}
