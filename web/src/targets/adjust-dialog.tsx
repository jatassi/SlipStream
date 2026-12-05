import { useState } from "react";

import { DialogActions } from "../account/dialog-actions";
import type { TargetsAdjustImpact, TargetsAdjustWork } from "../api/gen/model";
import { bytes, countWords, spanWords } from "../format";
import { Button } from "../ui/button";
import { Dialog } from "../ui/dialog";
import { RadioGroup } from "../ui/radio";
import { SignalLine } from "../ui/signal-line";
import { worksNounOf } from "../wanted/wanted-words";
import { changesWords } from "../works/page/adjusted-words";
// oxlint-disable-next-line import/max-dependencies -- the dialog shows the cost, the Works to pick and what each one changes
import { type Attempt, useAttempt } from "./attempt";
import { StepList } from "./backfill-steps";
import { MadeWorksTable } from "./made-works-table";
import { listed } from "./words";

export type Adjusting = {
  readonly name: string;
  readonly fromSave: boolean;
  readonly adjust: TargetsAdjustImpact;
  readonly save: (works: readonly string[]) => Promise<void>;
};

type Pick = "all" | "choose" | "none";

const works = worksNounOf(undefined);

const steps = ["Cost", "Works"] as const;

const extra = (size: number) =>
  size > 0 ? ` and needs ${bytes(size)} more while their torrents seed` : "";

function pickedOf(pick: Pick, picked: ReadonlySet<string>, rows: readonly TargetsAdjustWork[]) {
  return rows.filter((row) => pick === "all" || (pick === "choose" && picked.has(row.workId)));
}

/** "Adjust 412 Works after every other Conversion, which takes about 6 h and needs 31 GB more while their torrents seed." */
function restating(chosen: readonly TargetsAdjustWork[]): string {
  if (chosen.length === 0) {
    return `Save without adjusting any ${works.many}.`;
  }
  const seconds = chosen.reduce((sum, row) => sum + row.seconds, 0);
  const size = chosen.reduce((sum, row) => sum + row.bytes, 0);
  return `Adjust ${countWords(chosen.length, works)} after every other Conversion, which takes about ${spanWords(seconds)}${extra(size)}.`;
}

function CostStep({ adjust }: { adjust: TargetsAdjustImpact }) {
  return (
    <div className="flex flex-col gap-3 text-text">
      <p>{`Adjusting all ${countWords(adjust.works.length, works)} takes about ${spanWords(adjust.seconds)}${extra(adjust.bytes)}.`}</p>
      {adjust.nodes.length > 0 && (
        <p className="text-muted">{`SlipStream should adjust them on ${listed(adjust.nodes)}.`}</p>
      )}
      {adjust.lost > 0 && (
        <SignalLine tone="warn">
          {`Audio this drops from ${countWords(adjust.lost, works)} can't be brought back, because their torrents have stopped seeding.`}
        </SignalLine>
      )}
    </div>
  );
}

function WorksStep({
  adjust,
  pick,
  picked,
  chosen,
  onPick,
  onPicked,
}: {
  adjust: TargetsAdjustImpact;
  pick: Pick;
  picked: ReadonlySet<string>;
  chosen: readonly TargetsAdjustWork[];
  onPick: (pick: Pick) => void;
  onPicked: (picked: ReadonlySet<string>) => void;
}) {
  return (
    <>
      <RadioGroup
        label={`Which ${works.many} to adjust`}
        options={[
          { value: "all", label: "Adjust all" },
          { value: "choose", label: `Choose ${works.many}` },
          { value: "none", label: "Adjust none" },
        ]}
        value={pick}
        onValueChange={onPick}
      />
      {pick === "choose" && (
        <MadeWorksTable
          label={`${works.many} to adjust`}
          rows={adjust.works}
          picked={picked}
          onPicked={onPicked}
          changes={(row) => changesWords(row.drops, row.adds)}
        />
      )}
      <output className="text-text">{restating(chosen)}</output>
    </>
  );
}

function confirmWords(fromSave: boolean, count: number): string {
  if (count === 0) {
    return "Save";
  }
  return fromSave
    ? `Save and adjust ${countWords(count, works)}`
    : `Adjust ${countWords(count, works)}`;
}

function StepActions({
  at,
  saving,
  label,
  onAt,
  onClose,
}: {
  at: number;
  saving: Attempt;
  label: string;
  onAt: (at: number) => void;
  onClose: () => void;
}) {
  return (
    <DialogActions>
      <Button disabled={saving.busy} onClick={onClose}>
        Cancel
      </Button>
      {at > 0 && (
        <Button
          disabled={saving.busy}
          onClick={() => {
            onAt(at - 1);
          }}
        >
          Back
        </Button>
      )}
      {at === steps.length - 1 ? (
        <Button look="primary" busy={saving.busy} onClick={saving.run}>
          {label}
        </Button>
      ) : (
        <Button
          look="primary"
          onClick={() => {
            onAt(at + 1);
          }}
        >
          Next
        </Button>
      )}
    </DialogActions>
  );
}

function AdjustBody({
  adjusting: { fromSave, adjust, save },
  onClose,
}: {
  adjusting: Adjusting;
  onClose: () => void;
}) {
  const [at, setAt] = useState(0);
  const [pick, setPick] = useState<Pick>("all");
  const [picked, setPicked] = useState<ReadonlySet<string>>(new Set());
  const chosen = pickedOf(pick, picked, adjust.works);
  const saving = useAttempt(async () => {
    await save(chosen.map((row) => row.workId));
    onClose();
  });
  return (
    <div className="flex flex-col gap-4">
      <StepList steps={steps} at={at} />
      {at === 0 && <CostStep adjust={adjust} />}
      {at === 1 && (
        <WorksStep
          adjust={adjust}
          pick={pick}
          picked={picked}
          chosen={chosen}
          onPick={setPick}
          onPicked={setPicked}
        />
      )}
      {saving.failure}
      <StepActions
        at={at}
        saving={saving}
        label={confirmWords(fromSave, chosen.length)}
        onAt={setAt}
        onClose={onClose}
      />
    </div>
  );
}

/**
 * Asks which Works' downloaded files a Target save adjusts by its After
 * download choices: what it costs, which audio can't come back, and which
 * Works to adjust.
 */
export function AdjustDialog({
  adjusting,
  onClose,
}: {
  adjusting: Adjusting | undefined;
  onClose: () => void;
}) {
  return (
    <Dialog
      title={
        adjusting === undefined ? "Adjust" : `Adjust existing ${works.many} in ${adjusting.name}`
      }
      size={940}
      open={adjusting !== undefined}
      onOpenChange={(open) => {
        if (!open) {
          onClose();
        }
      }}
    >
      {adjusting !== undefined && <AdjustBody adjusting={adjusting} onClose={onClose} />}
    </Dialog>
  );
}
