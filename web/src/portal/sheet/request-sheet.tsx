import { useEffect, useMemo, useReducer, useRef, useState } from "react";

import type { RequestsMade, RequestsMemberWork } from "../../api/gen/model";
import type { IsoDay } from "../../format/days";
import { Button } from "../../ui/button";
import { Callout } from "../../ui/callout";
import { Sheet, SheetCloseButton } from "../../ui/sheet";
import { Switch } from "../../ui/switch";
import { type Answer, AnswerLine, toastAnswer } from "../answer";
import { closedWords, typeOf, useMemberContext } from "../context";
import { LimitLine } from "../limit-line";
// oxlint-disable-next-line import/max-dependencies -- the sheet lays out the limit, the callout, the picks, the note and the answer
import { useAsk } from "../work/ask";
import { NoteField, useNoteForm } from "../work/note-dialog";
import { type SheetFacts, pickShape, sheetFacts } from "./facts";
import { Levels } from "./levels";
import { type PickEvent, type Picks, emptyPicks, pickReducer } from "./picks";

function usePicks(work: RequestsMemberWork) {
  const shape = useMemo(() => pickShape(work), [work]);
  return useReducer((each: Picks, e: PickEvent) => pickReducer(each, e, shape), emptyPicks);
}

/**
 * Requests the picks with the note. A made Request clears the picks, shows
 * Requested on the button and closes the sheet, toasting the answer when it
 * says more than the Request's row on the page; a refusal stays in the sheet.
 */
function useSheetAsk(
  work: RequestsMemberWork,
  picks: Picks,
  dispatch: (e: PickEvent) => void,
  outDay: IsoDay | null,
  { onMade, onOpenChange }: Pick<RequestSheetProps, "onMade" | "onOpenChange">,
) {
  const { ask, answer, busy } = useAsk(work, onMade);
  const [sent, setSent] = useState(false);
  const [made, setMade] = useState(false);
  const form = useNoteForm(async (note) => {
    setMade(false);
    const asked = await ask(
      {
        levels: [...picks.levels],
        items: [...picks.items],
        future: picks.future,
        ...(note !== "" && { note }),
      },
      outDay,
    );
    if (asked) {
      dispatch({ all: false });
      dispatch({ future: false });
      setMade(true);
      setSent(true);
    }
    return asked;
  });
  useEffect(() => {
    const closing = sent
      ? setTimeout(() => {
          setSent(false);
          onOpenChange(false);
          if (answer?.news === true) {
            toastAnswer(answer, work.openIn);
          }
        }, sentMs)
      : undefined;
    return () => {
      clearTimeout(closing);
    };
  }, [sent, answer, work.openIn, onOpenChange]);
  return { form, answer: made ? null : answer, busy, sent };
}

/** How long Requested shows on the button before the sheet closes. */
const sentMs = 600;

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

/** True while the sheet's content runs on under its foot, so the foot needs a ground of its own. */
function useOverFoot() {
  const end = useRef<HTMLDivElement>(null);
  const [over, setOver] = useState(false);
  useEffect(() => {
    const seen = new IntersectionObserver(([entry]) => {
      setOver(entry?.isIntersecting === false);
    });
    if (end.current !== null) {
      seen.observe(end.current);
    }
    return () => {
      seen.disconnect();
    };
  }, []);
  return { end, over };
}

/**
 * The sheet's foot, in reach of a thumb: the answer to a refused Request,
 * and the one action. It sits on the sheet, and takes a ground and a
 * hairline only while the content scrolls under it.
 */
function Foot({
  answer,
  openIn,
  busy,
  sent,
  facts,
  onSubmit,
}: {
  answer: Answer | null;
  openIn: RequestsMemberWork["openIn"];
  busy: boolean;
  sent: boolean;
  facts: SheetFacts;
  onSubmit: () => void;
}) {
  const { end, over } = useOverFoot();
  return (
    <>
      <div ref={end} aria-hidden="true" className="mt-auto" />
      <div
        className={`sticky bottom-0 flex flex-col gap-3 pt-2 pb-(--safe-bottom) ${over ? "bg-overlay shadow-[0_-1px_0_var(--line)]" : ""}`}
      >
        {answer !== null && <AnswerLine answer={answer} openIn={openIn} />}
        <Button
          look="primary"
          busy={busy}
          icon={sent ? "check" : undefined}
          disabled={facts.empty || sent}
          className="self-end phone:self-stretch"
          onClick={onSubmit}
        >
          {sent ? "Requested" : facts.submit}
        </Button>
      </div>
    </>
  );
}

type RequestSheetProps = {
  work: RequestsMemberWork;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onMade?: ((made: RequestsMade) => void) | undefined;
};

/**
 * The request sheet, drawn from the Work's page with no read of its own:
 * the limit, Not out yet, the levels and Items to pick, new Items as they
 * air and a note, with the one action at its foot, where its answer shows.
 */
export function RequestSheet({ work, open, onOpenChange, onMade }: RequestSheetProps) {
  const ctx = useMemberContext();
  const [picks, dispatch] = usePicks(work);
  const facts = sheetFacts(work, picks, ctx);
  const { form, answer, busy, sent } = useSheetAsk(work, picks, dispatch, facts.outDay, {
    onMade,
    onOpenChange,
  });
  return (
    <Sheet
      title={work.label}
      fill
      open={open}
      onOpenChange={onOpenChange}
      actions={<SheetCloseButton label="Close" />}
    >
      <div className="flex flex-col gap-4">
        <LimitLine contentType={work.contentType} />
        {ctx.gate === "open" ? (
          <>
            {facts.pick !== null && <p className="text-body text-muted">{facts.pick}</p>}
            <Picking work={work} facts={facts} picks={picks} dispatch={dispatch} />
            <NoteField form={form} />
          </>
        ) : (
          <p className="text-body text-text">{closedWords[ctx.gate]}</p>
        )}
      </div>
      {ctx.gate === "open" && (
        <Foot
          answer={answer}
          openIn={work.openIn}
          busy={busy}
          sent={sent}
          facts={facts}
          onSubmit={() => {
            void form.handleSubmit();
          }}
        />
      )}
    </Sheet>
  );
}
