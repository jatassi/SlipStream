import { type ReactElement, useState } from "react";

import type { TrashChoice, TrashWaitingThing } from "../api/gen/model";
import { chooseTrashReviews, useListTrashReviewsSuspense } from "../api/gen/query/trash/trash";
import { useImpactSheet } from "../targets/impact-sheet";
import { Button } from "../ui/button";
import { Sheet } from "../ui/sheet";
import { toast } from "../ui/toast";
import { type Picked, ReviewThing, choiceKey } from "./review-thing";

const choicesOf = (
  reviews: readonly TrashWaitingThing[],
  picked: ReadonlyMap<string, Picked>,
): TrashChoice[] =>
  reviews.flatMap(({ tracking, fields }) =>
    fields.flatMap(({ field }): TrashChoice[] => {
      const choice = picked.get(choiceKey(tracking.id, field)) ?? "later";
      if (choice === "later") {
        return [];
      }
      return [{ tracking: tracking.id, choice, ...(field !== "" && { field }) }];
    }),
  );

const heldKeys = (reviews: readonly TrashWaitingThing[]): string[] =>
  reviews.flatMap(({ tracking, fields }) =>
    tracking.removed
      ? []
      : fields.flatMap(({ field, conflict }) => (conflict ? [] : [choiceKey(tracking.id, field)])),
  );

const choicesWords = (count: number) => (count === 1 ? "choice" : `${String(count)} choices`);

function Footer({
  held,
  chosen,
  onPick,
  onSave,
}: {
  held: readonly string[];
  chosen: number;
  onPick: (keys: readonly string[], choice: Picked) => void;
  onSave: () => void;
}) {
  return (
    <div className="flex flex-wrap justify-end gap-2">
      {held.length > 0 && (
        <Button
          onClick={() => {
            onPick(held, "apply");
          }}
        >
          Apply all
        </Button>
      )}
      <Button look="primary" disabled={chosen === 0} onClick={onSave}>
        {chosen === 0 ? "Save" : `Save ${String(chosen)} ${chosen === 1 ? "choice" : "choices"}`}
      </Button>
    </div>
  );
}

/** The sheet's choices so far, by choiceKey. */
function usePicks() {
  const [picked, setPicked] = useState<ReadonlyMap<string, Picked>>(new Map());
  return {
    picked,
    pick: (keys: readonly string[], choice: Picked) => {
      setPicked((before) => new Map([...before, ...keys.map((key) => [key, choice] as const)]));
    },
    clear: () => {
      setPicked(new Map());
    },
  };
}

/**
 * Every change from TRaSH Guides that waits for the Admin, chosen field by
 * field and saved together with one Impact.
 */
export function useReviewSheet(): { readonly open: () => void; readonly sheet: ReactElement } {
  const [open, setOpen] = useState(false);
  const { reviews } = useListTrashReviewsSuspense().data;
  const { picked, pick, clear } = usePicks();
  const impact = useImpactSheet();
  const choices = choicesOf(reviews, picked);
  const held = heldKeys(reviews);
  const save = () => {
    setOpen(false);
    void impact.save({
      title: "Changes from TRaSH Guides",
      action: "Save",
      run: (changing) => chooseTrashReviews({ choices }, changing),
      done: () => {
        clear();
        toast(`Saved your ${choicesWords(choices.length)}.`);
      },
    });
  };
  return {
    open: () => {
      setOpen(true);
    },
    sheet: (
      <>
        <Sheet title="Changes from TRaSH Guides" open={open} onOpenChange={setOpen}>
          <div className="flex flex-col gap-6">
            {reviews.map((thing) => (
              <ReviewThing
                key={thing.tracking.id}
                thing={thing}
                pickedOf={(field) => picked.get(choiceKey(thing.tracking.id, field)) ?? "later"}
                onPick={(field, choice) => {
                  pick([choiceKey(thing.tracking.id, field)], choice);
                }}
              />
            ))}
            <Footer held={held} chosen={choices.length} onPick={pick} onSave={save} />
          </div>
        </Sheet>
        {impact.sheet}
      </>
    ),
  };
}
