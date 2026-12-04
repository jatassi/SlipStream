import type { TrashOffered } from "../../api/gen/model";
import { DraftField } from "../../targets/field";
import { type Choice, type Row, adding, keep } from "../../trash/first-run";
import { formatsCount, leftOutWords, unrefusedWords } from "../../trash/words";
import { useClock } from "../../ui/clock";
import { Details } from "../../ui/details";
import { Fact, Facts } from "../../ui/facts";
import { Select } from "../../ui/select";
import { whenWords } from "../../ui/time-words";

const optionsOf = (
  row: Row,
  starter: string | undefined,
  sentence: (offered: TrashOffered) => string,
) => [
  ...row.offered.map((one) => ({
    value: one.trashId,
    label: one.recommended ? `${one.name} · Recommended` : one.name,
    group: one.group,
    description: sentence(one),
  })),
  {
    value: keep,
    label:
      starter === undefined ? "Keep SlipStream's Targets" : `Keep SlipStream's ${starter} Target`,
  },
];

/** A kind of media's select of quality profiles, its plain sentence and its new Target's name. */
export function TypeRow({
  row,
  choice,
  name,
  problem,
  starter,
  sentence,
  onChoice,
}: {
  row: Row;
  choice: Choice;
  name: string | undefined;
  problem: string | undefined;
  starter: string | undefined;
  sentence: (offered: TrashOffered) => string;
  onChoice: (choice: Choice) => void;
}) {
  const picked = row.offered.find((one) => one.trashId === choice.pick);
  return (
    <li aria-label={row.type.name} className="flex flex-col gap-2 px-4 py-3">
      <Select
        label={row.type.name}
        options={optionsOf(row, starter, sentence)}
        value={choice.pick}
        onValueChange={(pick) => {
          onChoice({ pick, name: undefined });
        }}
      />
      {picked !== undefined && <p className="text-small text-muted">{sentence(picked)}</p>}
      {picked?.tracked !== null && picked?.tracked !== undefined && (
        <p className="text-small text-muted">It&apos;s already the Target {picked.tracked.name}.</p>
      )}
      {name !== undefined && (
        <DraftField
          label="Target name"
          value={name}
          error={problem}
          onChange={(next) => {
            onChoice({ ...choice, name: next });
          }}
        />
      )}
    </li>
  );
}

function RowFacts({
  row,
  offered,
  quality,
}: {
  row: Row;
  offered: TrashOffered;
  quality: (key: string) => string;
}) {
  return (
    <Facts look="well">
      <Fact label={row.type.name}>{offered.name}</Fact>
      <Fact label="Custom Formats">{formatsCount(offered.formats)}</Fact>
      <Fact label="Qualities">
        {offered.tiers
          .flatMap((tier) => tier ?? [])
          .map((key) => quality(key))
          .join(", ")}
      </Fact>
      {(offered.leftOut.length > 0 || offered.unrefused.length > 0) && (
        <Fact label="Refused">
          <ul>
            {offered.leftOut.length > 0 && <li>{leftOutWords(offered.leftOut)}</li>}
            {offered.unrefused.map((one) => (
              <li key={one.name}>{unrefusedWords(one, quality)}</li>
            ))}
          </ul>
        </Fact>
      )}
    </Facts>
  );
}

/** The snapshot's date and, per row that adds a Target, what Continue brings in. */
export function Machinery({
  rows,
  choices,
  date,
  quality,
}: {
  rows: readonly Row[];
  choices: readonly Choice[];
  date: string | undefined;
  quality: (key: string) => string;
}) {
  const clock = useClock();
  return (
    <Details>
      <div className="mt-2 flex flex-col gap-3">
        {date !== undefined && <p>TRaSH Guides {whenWords(date, "asOf", clock)}.</p>}
        {rows.map((row, at) => {
          const offered = adding(row, choices[at]);
          return (
            offered !== undefined && (
              <RowFacts key={row.type.id} row={row} offered={offered} quality={quality} />
            )
          );
        })}
      </div>
    </Details>
  );
}
