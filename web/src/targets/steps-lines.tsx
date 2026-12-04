import { use } from "react";

import type { TargetsStepsView } from "../api/gen/model";
import { Button } from "../ui/button";
import { useAttempt } from "./attempt";
import { refusedConversion } from "./conversion-words";
import type { TargetDraft } from "./draft";
import { stepsOn } from "./steps-draft";
import { allOffWords, notAdjustedWords, olderFilesWords } from "./steps-words";
import { SavedAdjustContext } from "./target-save";

function AdjustLine({
  words,
  draft,
  adjust,
}: {
  words: string;
  draft: TargetDraft;
  adjust: (draft: TargetDraft) => Promise<void>;
}) {
  const opening = useAttempt(async () => {
    try {
      await adjust(draft);
    } catch (error) {
      throw refusedConversion(error, draft);
    }
  });
  return (
    <div className="flex flex-col items-start gap-2">
      <div className="flex flex-wrap items-center gap-3">
        <p className="text-text">{words}</p>
        <Button busy={opening.busy} onClick={opening.run}>
          Adjust…
        </Button>
      </div>
      {opening.failure}
    </div>
  );
}

function CountLine({ words, draft }: { words: string; draft: TargetDraft }) {
  const saved = use(SavedAdjustContext);
  return saved === undefined ? (
    <p className="text-text">{words}</p>
  ) : (
    <AdjustLine words={words} draft={draft} adjust={saved.adjust} />
  );
}

/** The files the saved choices left behind, each line with Adjust…, or what stays once every choice is off. */
export function StepsCounts({ draft, view }: { draft: TargetDraft; view: TargetsStepsView }) {
  if (!stepsOn(draft.steps)) {
    return view.adjustedFiles > 0 && <p className="text-text">{allOffWords(view.adjustedFiles)}</p>;
  }
  return (
    <>
      {view.olderFiles > 0 && <CountLine words={olderFilesWords(view.olderFiles)} draft={draft} />}
      {view.notAdjusted > 0 && (
        <CountLine words={notAdjustedWords(view.notAdjusted)} draft={draft} />
      )}
    </>
  );
}
