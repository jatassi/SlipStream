import { useState } from "react";

import type { SettingLimitField, SettingLimitValue } from "../api/gen/model";
import { countWords, nounOf } from "../format";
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
import { Switch } from "./switch";

const noLimit = "No limit";

const limitWords = (field: SettingLimitField, limit: SettingLimitValue): string => {
  if (limit.noLimit === true) {
    return noLimit;
  }
  return limit.count === 0 ? field.zero : countWords(limit.count, field.unit);
};

const limitRange = (field: SettingLimitField) =>
  `Between ${field.min} and ${countWords(field.max, field.unit)}, or ${noLimit}.`;

function parseLimit(field: SettingLimitField, amount: string): Draft<"limit"> {
  if (!/^\d+$/u.test(amount.trim())) {
    return { refused: limitRange(field) };
  }
  const count = Number(amount);
  return count < field.min || count > field.max
    ? { refused: limitRange(field) }
    : { value: { count } };
}

function LimitControl({ field, busy, invalid, disabled, submit, onEdit }: ControlProps<"limit">) {
  const unlimited = field.value.noLimit === true;
  const [amount, setAmount] = useState(String(unlimited ? field.default.count : field.value.count));
  const zero = amount.trim() === "0";
  return (
    <form
      onSubmit={onSubmit(() => {
        submit(parseLimit(field, amount));
      })}
    >
      <AmountInput
        label={field.label}
        value={amount}
        invalid={invalid}
        disabled={disabled || unlimited}
        inputMode="numeric"
        onChange={(value) => {
          setAmount(value);
          onEdit();
        }}
      >
        <span className="flex items-center gap-4">
          <span className={unitLook}>{zero ? field.zero : nounOf(Number(amount), field.unit)}</span>
          <Switch
            label={noLimit}
            checked={unlimited}
            disabled={disabled || busy}
            onCheckedChange={(on) => {
              submit(on ? { value: { count: 0, noLimit: true } } : parseLimit(field, amount));
            }}
          />
        </span>
        <SaveButton shown={!unlimited && amount.trim() !== String(field.value.count)} busy={busy} />
      </AmountInput>
    </form>
  );
}

export const limitKind: Kind<"limit"> = {
  words: (field) => limitWords(field, field.value),
  hints: (field) => [
    [
      defaultHint(field, limitWords(field, field.default)),
      limitRange(field),
      `0 means ${field.zero.toLowerCase()}.`,
    ].join(" "),
  ],
  Control: LimitControl,
};
