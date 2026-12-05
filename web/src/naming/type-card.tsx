import { useEffect, useId } from "react";

import type { NamingTypeNaming, WorksContentType } from "../api/gen/model";
import { useListNamingTokensSuspense } from "../api/gen/query/naming/naming";
import { Button } from "../ui/button";
import { Details } from "../ui/details";
import { Refusal } from "../ui/setting-parts";
import { type Draft, cardOf } from "./card";
import { CardFields } from "./card-fields";
import type { Lead } from "./recommendation";
import { type Refusal as Refused, useNamingCard } from "./use-naming-card";

/** The lead's button, then a refused save or what the save check refuses in the stored settings. */
function LeadAction({
  lead,
  naming,
  refusal,
  busy,
  onSave,
  onReview,
}: {
  lead: Lead;
  naming: NamingTypeNaming;
  refusal: Refused;
  busy: boolean;
  onSave: (values: Readonly<Record<string, unknown>>) => void;
  onReview: () => void;
}) {
  const labels = new Map(naming.settings.map((setting) => [setting.key, setting.label]));
  const shown = refusal.length > 0 ? refusal : naming.problems;
  const { action } = lead;
  return (
    <div className="flex flex-col items-start gap-2 py-1">
      {action !== undefined && (
        <Button
          size="small"
          busy={busy}
          onClick={() => {
            if (action.kind === "save") {
              onSave(action.values);
            } else {
              onReview();
            }
          }}
        >
          {action.label}
        </Button>
      )}
      {shown.length > 0 && (
        <ul className="flex flex-col gap-1">
          {shown.map(({ key, sentence }) => {
            const label = key === undefined ? undefined : labels.get(key);
            return (
              <li key={`${key}:${sentence}`}>
                <Refusal error={label === undefined ? sentence : `${label}: ${sentence}`} />
              </li>
            );
          })}
        </ul>
      )}
    </div>
  );
}

function Heading({
  id,
  name,
  onTrash,
}: {
  id: string;
  name: string;
  onTrash: (() => void) | undefined;
}) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-2">
      <h3 id={id} className="text-dialog-title font-title text-text">
        {name}
      </h3>
      {onTrash !== undefined && (
        <Button size="small" look="ghost" onClick={onTrash}>
          Use TRaSH Guides&apos; file names
        </Button>
      )}
    </div>
  );
}

type TypeCardProps = {
  readonly type: WorksContentType;
  readonly naming: NamingTypeNaming;
  /** Takes the card's unsaved values after each change, for the file name tester to name under. */
  readonly onDraft: (draft: Draft) => void;
  /** Opens Use TRaSH Guides' file names, for a Content Type TRaSH Guides names. */
  readonly onTrash?: () => void;
};

/**
 * One Content Type's naming. It leads with what to do and its button, and
 * Details holds the settings, edited as one draft and saved together.
 */
export function TypeCard({ type, naming, onDraft, onTrash }: TypeCardProps) {
  const titleId = useId();
  const { fields } = useListNamingTokensSuspense(type.id).data;
  const { draft, preview, refusal, busy, lead, review, sheet, change, save, saveDraft, discard } =
    useNamingCard(type, naming);
  useEffect(() => {
    onDraft(draft);
  }, [onDraft, draft]);
  return (
    <article
      id={type.id}
      aria-labelledby={titleId}
      className="flex scroll-mt-20 flex-col gap-2 rounded-card bg-lift-content p-4"
    >
      <Heading id={titleId} name={type.name} onTrash={onTrash} />
      <Details
        fields
        summary={lead.sentence}
        action={
          <LeadAction
            lead={lead}
            naming={naming}
            refusal={refusal}
            busy={busy}
            onSave={(values) => void save(values)}
            onReview={review}
          />
        }
      >
        <CardFields
          type={type}
          card={cardOf(naming)}
          tokens={fields}
          draft={draft}
          preview={preview}
          busy={busy}
          onChange={change}
          onSave={() => void saveDraft()}
          onDiscard={discard}
        />
      </Details>
      {sheet}
    </article>
  );
}
