import { useMemo, useReducer } from "react";

import type { RequestsMade, RequestsMemberWork } from "../../api/gen/model";
import type { IsoDay } from "../../format/days";
import { Button } from "../../ui/button";
import { Callout } from "../../ui/callout";
import { Sheet } from "../../ui/sheet";
import { Switch } from "../../ui/switch";
import { AnswerLine } from "../answer";
import { type RequestGate, typeOf, useMemberContext } from "../context";
import { LimitLine } from "../limit-line";
// oxlint-disable-next-line import/max-dependencies -- the sheet lays out the limit, the callout, the steps, the picks, the note and the answer
import { usePortalMine } from "../mine";
import { useAsk } from "../work/ask";
import { NoteField, useNoteForm } from "../work/note-dialog";
import { type SheetFacts, pickShape, sheetFacts } from "./facts";
import { HowItWorks } from "./how-it-works";
import { Levels } from "./levels";
import { type PickEvent, type Picks, emptyPicks, pickReducer } from "./picks";

/** Why a Member can't request, in place of the request actions. */
const closedWords: { readonly [G in Exclude<RequestGate, "open">]: string } = {
  off: "An Admin has turned Requests off. You can't request anything right now.",
  none: "You can't request anything right now.",
};

function usePicks(work: RequestsMemberWork) {
  const shape = useMemo(() => pickShape(work), [work]);
  return useReducer((each: Picks, e: PickEvent) => pickReducer(each, e, shape), emptyPicks);
}

/** Requests the picks with the note, and clears the picks once a Request is made. */
function useSheetAsk(
  work: RequestsMemberWork,
  picks: Picks,
  dispatch: (e: PickEvent) => void,
  outDay: IsoDay | null,
  onMade: ((made: RequestsMade) => void) | undefined,
) {
  const { ask, answer, busy } = useAsk(work, onMade);
  const form = useNoteForm(async (note) => {
    const made = await ask(
      {
        levels: [...picks.levels],
        items: [...picks.items],
        future: picks.future,
        ...(note !== "" && { note }),
      },
      outDay,
    );
    if (made) {
      dispatch({ all: false });
      dispatch({ future: false });
    }
    return made;
  });
  return { form, answer, busy };
}

function Picking({
  work,
  facts,
  picks,
  dispatch,
}: {
  work: RequestsMemberWork;
  facts: SheetFacts;
  picks: Picks;
  dispatch: (e: PickEvent) => void;
}) {
  const type = typeOf(useMemberContext(), work.contentType);
  return (
    <>
      {facts.notOut !== null && (
        <Callout tone="wait" chip="Not out yet">
          {facts.notOut}
        </Callout>
      )}
      {facts.teaches && <HowItWorks work={work} type={type} out={facts.notOut !== null} />}
      <Levels levels={facts.levels} type={type} dispatch={dispatch} />
      {work.grows && (
        <Switch
          label={`New ${type.item.many.toLowerCase()} as they air`}
          checked={picks.future}
          onCheckedChange={(future) => {
            dispatch({ future });
          }}
        />
      )}
    </>
  );
}

/**
 * The request sheet, drawn from the Work's page with no read of its own:
 * the limit, Not out yet, How a Request works for a first Request, the
 * levels and Items to pick, new Items as they air, a note, and the answer.
 */
export function RequestSheet({
  work,
  open,
  onOpenChange,
  onMade,
}: {
  work: RequestsMemberWork;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onMade?: ((made: RequestsMade) => void) | undefined;
}) {
  const ctx = useMemberContext();
  const [picks, dispatch] = usePicks(work);
  const facts = sheetFacts(work, picks, ctx, usePortalMine().counts);
  const { form, answer, busy } = useSheetAsk(work, picks, dispatch, facts.outDay, onMade);
  const submit = (
    <Button
      look="primary"
      busy={busy}
      disabled={facts.empty}
      onClick={() => {
        void form.handleSubmit();
      }}
    >
      {facts.submit}
    </Button>
  );
  return (
    <Sheet
      title={work.label}
      fill
      open={open}
      onOpenChange={onOpenChange}
      actions={ctx.gate === "open" ? submit : undefined}
    >
      <div className="flex flex-col gap-4">
        <LimitLine />
        {ctx.gate === "open" ? (
          <>
            <Picking work={work} facts={facts} picks={picks} dispatch={dispatch} />
            <NoteField form={form} />
          </>
        ) : (
          <p className="text-body text-text">{closedWords[ctx.gate]}</p>
        )}
        {answer !== null && <AnswerLine answer={answer} openIn={work.openIn} />}
      </div>
    </Sheet>
  );
}
