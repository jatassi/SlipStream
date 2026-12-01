import { useState } from "react";

import type { SettingCountField, SettingDurationField } from "../api/gen/model";
import { countWords, durationWords, nounOf } from "../format";
import { Segmented } from "./segmented";
import {
  AmountInput,
  type ControlProps,
  type Draft,
  type Kind,
  SaveButton,
  defaultHint,
  onSubmit,
  unitLook,
} from "./setting-kind";

const durationUnits = [
  { seconds: 86_400, one: "day", many: "days" },
  { seconds: 3600, one: "h", many: "h" },
  { seconds: 60, one: "min", many: "min" },
  { seconds: 1, one: "s", many: "s" },
] as const;

type DurationUnit = (typeof durationUnits)[number];

const stepWords: Readonly<Record<number, string>> = {
  1: "seconds",
  60: "minutes",
  3600: "hours",
  86_400: "days",
};

function unitsOf(field: SettingDurationField): readonly DurationUnit[] {
  return durationUnits.filter(
    (unit) =>
      unit.seconds % field.step === 0 && (unit.seconds <= field.max || unit.seconds === field.step),
  );
}

const unitFor = (seconds: number, units: readonly DurationUnit[]): DurationUnit =>
  units.find((unit) => seconds > 0 && seconds % unit.seconds === 0) ??
  units.at(-1) ??
  durationUnits[3];

// The hints word an amount in the units the picker offers: "0 h", never "0 s".
function amountWords(seconds: number, units: readonly DurationUnit[]): string {
  const unit = unitFor(seconds, units);
  const count = seconds / unit.seconds;
  return `${grouped.format(count)} ${nounOf(count, unit)}`;
}

const grouped = new Intl.NumberFormat("en");

const durationRange = (field: SettingDurationField) => {
  const units = unitsOf(field);
  return `Between ${amountWords(field.min, units)} and ${amountWords(field.max, units)}.`;
};

function parseDuration(
  field: SettingDurationField,
  amount: string,
  unit: DurationUnit,
): Draft<"duration"> {
  const seconds = Math.round(Number(amount) * unit.seconds * 1000) / 1000;
  if (amount.trim() === "" || !Number.isFinite(seconds)) {
    return { refused: durationRange(field) };
  }
  if (seconds < field.min && field.floor !== undefined) {
    return { refused: `Use ${amountWords(field.min, unitsOf(field))} or longer. ${field.floor}` };
  }
  if (seconds < field.min || seconds > field.max) {
    return { refused: durationRange(field) };
  }
  if (!Number.isInteger(seconds) || seconds % field.step !== 0) {
    return { refused: `In whole ${stepWords[field.step] ?? "steps"}.` };
  }
  return { value: seconds };
}

function UnitPicker({
  field,
  units,
  unit,
  amount,
  disabled,
  onPick,
}: {
  field: SettingDurationField;
  units: readonly DurationUnit[];
  unit: DurationUnit;
  amount: string;
  disabled: boolean;
  onPick: (unit: DurationUnit) => void;
}) {
  const wordOf = (candidate: DurationUnit) => nounOf(Number(amount), candidate);
  return units.length === 1 ? (
    <span className={unitLook}>{wordOf(unit)}</span>
  ) : (
    <Segmented
      label={`${field.label} unit`}
      options={units.map((candidate) => ({ value: candidate.many, label: wordOf(candidate) }))}
      value={unit.many}
      disabled={disabled}
      onValueChange={(many) => {
        onPick(units.find((candidate) => candidate.many === many) ?? unit);
      }}
    />
  );
}

function DurationControl({
  field,
  busy,
  invalid,
  disabled,
  submit,
  onEdit,
}: ControlProps<"duration">) {
  const units = unitsOf(field);
  const [unit, setUnit] = useState(() => unitFor(field.value, units));
  const [amount, setAmount] = useState(() => String(field.value / unit.seconds));
  return (
    <form
      onSubmit={onSubmit(() => {
        submit(parseDuration(field, amount, unit));
      })}
    >
      <AmountInput
        label={field.label}
        value={amount}
        invalid={invalid}
        disabled={disabled}
        inputMode="decimal"
        onChange={(value) => {
          setAmount(value);
          onEdit();
        }}
      >
        <UnitPicker
          field={field}
          units={units}
          unit={unit}
          amount={amount}
          disabled={disabled}
          onPick={(picked) => {
            setUnit(picked);
            onEdit();
          }}
        />
        <SaveButton
          shown={amount.trim() === "" || Number(amount) * unit.seconds !== field.value}
          busy={busy}
        />
      </AmountInput>
    </form>
  );
}

export const durationKind: Kind<"duration"> = {
  words: (field) => durationWords(field.value),
  hints: (field) => [
    ...(field.description === undefined ? [] : [field.description]),
    `${defaultHint(field, amountWords(field.default, unitsOf(field)))} ${durationRange(field)}`,
    ...(field.floor === undefined
      ? []
      : [`Use ${amountWords(field.min, unitsOf(field))} or longer. ${field.floor}`]),
  ],
  Control: DurationControl,
};

const countAmount = (field: SettingCountField, count: number): string =>
  count === 0 && field.zero !== undefined ? field.zero : countWords(count, field.unit);

const countRange = (field: SettingCountField) =>
  `Between ${field.min} and ${countWords(field.max, field.unit)}.`;

function parseCount(field: SettingCountField, amount: string): Draft<"count"> {
  if (!/^\d+$/u.test(amount.trim())) {
    return { refused: countRange(field) };
  }
  const count = Number(amount);
  if (count < field.min && field.floor !== undefined) {
    return { refused: `At least ${countWords(field.min, field.unit)}. ${field.floor}` };
  }
  return count < field.min || count > field.max ? { refused: countRange(field) } : { value: count };
}

function CountControl({ field, busy, invalid, disabled, submit, onEdit }: ControlProps<"count">) {
  const [amount, setAmount] = useState(String(field.value));
  const zero = amount.trim() === "0" && field.zero !== undefined;
  return (
    <form
      onSubmit={onSubmit(() => {
        submit(parseCount(field, amount));
      })}
    >
      <AmountInput
        label={field.label}
        value={amount}
        invalid={invalid}
        disabled={disabled}
        inputMode="numeric"
        onChange={(value) => {
          setAmount(value);
          onEdit();
        }}
      >
        <span className={unitLook}>{zero ? field.zero : nounOf(Number(amount), field.unit)}</span>
        <SaveButton shown={amount.trim() !== String(field.value)} busy={busy} />
      </AmountInput>
    </form>
  );
}

export const countKind: Kind<"count"> = {
  words: (field) => countAmount(field, field.value),
  hints: (field) => [
    [
      defaultHint(field, countAmount(field, field.default)),
      countRange(field),
      ...(field.zero === undefined ? [] : [`0 means ${field.zero.toLowerCase()}.`]),
    ].join(" "),
    ...(field.floor === undefined
      ? []
      : [`At least ${countWords(field.min, field.unit)}. ${field.floor}`]),
  ],
  Control: CountControl,
};
