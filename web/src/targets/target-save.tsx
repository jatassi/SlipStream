import { type ReactElement, createContext, useState } from "react";

import type { TargetsTarget } from "../api/gen/model";
import { updateTarget } from "../api/gen/query/targets/targets";
import { toast } from "../ui/toast";
import { type Adjusting, AdjustDialog } from "./adjust-dialog";
import { type TargetDraft, bodyOf } from "./draft";
import { useImpactSheet } from "./impact-sheet";
import { type Remaking, RemakeDialog } from "./remake-dialog";
import type { ImpactChange } from "./use-impact-save";

/** The Works the Admin picked to remake, with their file count, and to adjust. */
type Picks = {
  readonly remake: readonly string[];
  readonly remakeFiles: number;
  readonly adjust: readonly string[];
};

const none: Picks = { remake: [], remakeFiles: 0, adjust: [] };

const changeOf = (
  target: TargetsTarget,
  draft: TargetDraft,
  picks: Picks,
  onSaved: () => Promise<void> | void,
): ImpactChange => ({
  title: `Save ${target.name}`,
  action: "Save",
  run: (changing) =>
    updateTarget(
      target.id,
      {
        ...bodyOf(draft),
        ...(picks.remake.length > 0 && { remake: [...picks.remake] }),
        ...(picks.adjust.length > 0 && { adjust: [...picks.adjust] }),
      },
      {
        ...changing,
        ...(picks.remakeFiles > 0 && { confirmRemake: picks.remakeFiles }),
        ...(picks.adjust.length > 0 && { confirmAdjust: picks.adjust.length }),
      },
    ),
  done: async () => {
    toast(`Saved ${draft.name.trim()}.`);
    await onSaved();
  },
});

/** How the saved Target's editor opens the Adjust dialog for its downloaded files. */
export type SavedAdjust = {
  readonly adjust: (draft: TargetDraft) => Promise<void>;
};

export const SavedAdjustContext = createContext<SavedAdjust | undefined>(undefined);

type Start = "save" | "remake" | "adjust";

function useSaveDialogs(sheet: ReactElement) {
  const [remaking, setRemaking] = useState<Remaking>();
  const [adjusting, setAdjusting] = useState<Adjusting>();
  return {
    setRemaking,
    setAdjusting,
    dialogs: (
      <>
        <RemakeDialog
          remaking={remaking}
          onClose={() => {
            setRemaking(undefined);
          }}
        />
        <AdjustDialog
          adjusting={adjusting}
          onClose={() => {
            setAdjusting(undefined);
          }}
        />
        {sheet}
      </>
    ),
  };
}

type Opening = {
  readonly target: TargetsTarget;
  readonly onSaved: () => Promise<void> | void;
  readonly impact: ReturnType<typeof useImpactSheet>;
  readonly setRemaking: (remaking: Remaking) => void;
  readonly setAdjusting: (adjusting: Adjusting) => void;
};

/** Previews the draft, then opens the dialogs its save owes, Remake first, or goes on to the Impact sheet. */
async function offer(
  { target, onSaved, impact, setRemaking, setAdjusting }: Opening,
  draft: TargetDraft,
  start: Start,
) {
  const commit = (picks: Picks) => impact.save(changeOf(target, draft, picks, onSaved));
  const { impact: previewed } = await updateTarget(target.id, bodyOf(draft), { preview: true });
  const { remake, adjust } = previewed;
  const remakes = start === "remake" || (start === "save" && remake.older > 0);
  const adjusts = start === "adjust" || adjust.works.length > 0;
  const toAdjust = (picks: Picks) => {
    setAdjusting({
      name: target.name,
      fromSave: start === "save",
      adjust,
      save: (works) => commit({ ...picks, adjust: works }),
    });
  };
  const next = async (picks: Picks) => {
    if (adjusts) {
      toAdjust(picks);
      return;
    }
    await commit(picks);
  };
  if (remakes) {
    setRemaking({
      name: target.name,
      fromSave: start === "save" && !adjusts,
      remake,
      save: (works, files) => next({ ...none, remake: works, remakeFiles: files }),
    });
  } else if (adjusts) {
    toAdjust(none);
  } else {
    await impact.saveFrom(changeOf(target, draft, none, onSaved), previewed);
  }
}

/**
 * Saves a Target through the remake dialog while files made with older
 * Conversion settings remain, then through the adjust dialog while its After
 * download choices would change downloaded files, then through the Impact
 * sheet when the change reaches Works. `remake` and `adjust` open their
 * dialogs on their own.
 */
export function useTargetSave(
  target: TargetsTarget,
  onSaved: () => Promise<void> | void,
): {
  readonly save: (draft: TargetDraft) => Promise<void>;
  readonly remake: (draft: TargetDraft) => Promise<void>;
  readonly adjust: (draft: TargetDraft) => Promise<void>;
  readonly dialogs: ReactElement;
} {
  const impact = useImpactSheet();
  const { setRemaking, setAdjusting, dialogs } = useSaveDialogs(impact.sheet);

  const at = { target, onSaved, impact, setRemaking, setAdjusting };
  return {
    save: (draft) => offer(at, draft, "save"),
    remake: (draft) => offer(at, draft, "remake"),
    adjust: (draft) => offer(at, draft, "adjust"),
    dialogs,
  };
}
