import { Field, Input, type InputProps } from "@jatassi/kit";
import type { ReactNode } from "react";

import type {
  SettingAddressField,
  SettingAmount,
  SettingChoiceField,
  SettingCountField,
  SettingDurationField,
  SettingFileField,
  SettingFolderField,
  SettingIPField,
  SettingLimitField,
  SettingLimitValue,
  SettingListField,
  SettingListenField,
  SettingRateField,
  SettingSizeField,
  SettingSpaceField,
  SettingSwitchField,
  SettingTemplateField,
  SettingTimes,
  SettingWindowField,
  SettingZoneField,
} from "../api/gen/model";
import { Button } from "./button";

export type Fields = {
  duration: SettingDurationField;
  count: SettingCountField;
  choice: SettingChoiceField;
  window: SettingWindowField;
  listen: SettingListenField;
  switch: SettingSwitchField;
  rate: SettingRateField;
  address: SettingAddressField;
  folder: SettingFolderField;
  file: SettingFileField;
  space: SettingSpaceField;
  template: SettingTemplateField;
  list: SettingListField;
  size: SettingSizeField;
  ip: SettingIPField;
  limit: SettingLimitField;
  zone: SettingZoneField;
};

export type Values = {
  duration: number;
  count: number;
  choice: string;
  window: SettingTimes;
  listen: string;
  switch: boolean;
  rate: number;
  address: string;
  folder: string;
  file: string;
  space: SettingAmount;
  template: string;
  list: string[];
  size: number;
  ip: string;
  limit: SettingLimitValue;
  zone: string;
};

export type SettingKind = keyof Fields;

export type Setting = Fields[SettingKind];

export type Draft<K extends SettingKind> = { value: Values[K] } | { refused: string };

export type ControlProps<K extends SettingKind> = {
  field: Fields[K];
  busy: boolean;
  invalid: boolean;
  disabled: boolean;
  submit: (draft: Draft<K>) => void;
  onEdit: () => void;
};

export type Kind<K extends SettingKind> = {
  words: (field: Fields[K]) => string;
  hints: (field: Fields[K]) => readonly string[];
  Control: (props: ControlProps<K>) => ReactNode;
};

export const labelLook = "text-small font-strong text-muted";

export const inputLook = "tabular-nums disabled:opacity-40";

export const controlRow = "flex flex-wrap items-end gap-x-2 gap-y-1.5";

export const unitLook = "text-body text-muted";

export const defaultHint = (field: Setting, words: string): string => {
  if (field.defaultFrom === undefined) {
    return `Default ${words}.`;
  }
  return words === ""
    ? `Default from ${field.defaultFrom}.`
    : `Default ${words}, from ${field.defaultFrom}.`;
};

export function SaveButton({ shown, busy }: { shown: boolean; busy: boolean }) {
  return shown || busy ? (
    <Button type="submit" size="small" busy={busy}>
      Save
    </Button>
  ) : null;
}

export function onSubmit(submit: () => void) {
  return (event: { preventDefault: () => void }) => {
    event.preventDefault();
    submit();
  };
}

/**
 * A setting's input on the kit's Field, which names it by the label above.
 * `children` are the controls after the input on its line, such as a unit
 * and Save; they stay outside the label. The setting's row decides whether
 * it is invalid or disabled, and shows the reason below the control.
 */
export function SettingInput({
  label,
  invalid,
  disabled,
  className,
  wide = false,
  children,
  ...input
}: Omit<InputProps, "id" | "aria-invalid" | "disabled" | "className" | "children"> & {
  label: string;
  invalid: boolean;
  disabled: boolean;
  className: string;
  /** The field takes its row's width, for text that can run long. */
  wide?: boolean;
  children?: ReactNode;
}) {
  const control = (
    <Input
      {...input}
      aria-invalid={invalid || undefined}
      disabled={disabled}
      className={`${className} ${inputLook}`}
    />
  );
  return (
    <Field label={label} className={wide ? "min-w-0 self-stretch" : "min-w-0"}>
      {children === undefined ? (
        control
      ) : (
        <div className="flex flex-wrap items-center gap-2">
          {control}
          {children}
        </div>
      )}
    </Field>
  );
}

export function AmountInput({
  label,
  value,
  invalid,
  disabled,
  inputMode,
  onChange,
  children,
}: {
  label: string;
  value: string;
  invalid: boolean;
  disabled: boolean;
  inputMode: "decimal" | "numeric";
  onChange: (value: string) => void;
  children?: ReactNode;
}) {
  return (
    <SettingInput
      label={label}
      invalid={invalid}
      disabled={disabled}
      inputMode={inputMode}
      value={value}
      onValueChange={onChange}
      className="w-20"
    >
      {children}
    </SettingInput>
  );
}
