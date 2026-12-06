import { Radio, RadioGroup as KitRadioGroup } from "@jatassi/kit";
import { type ReactNode, useId } from "react";

/** A description sits under its label and is read as the radio's description. */
export type RadioOption<V extends string> = { value: V; label: string; description?: string };

function RadioRow<V extends string>({
  option,
  noteId,
}: {
  option: RadioOption<V>;
  noteId: string;
}) {
  return (
    <div className="flex flex-col">
      <Radio
        value={option.value}
        {...(option.description !== undefined && { "aria-describedby": noteId })}
      >
        {option.label}
      </Radio>
      {option.description !== undefined && (
        <p id={noteId} className="mb-1 pl-6.5 text-small text-muted">
          {option.description}
        </p>
      )}
    </div>
  );
}

/** With `labelShown`, the label sits above the radios as a field's label does. */
export function RadioGroup<V extends string>({
  label,
  labelShown = false,
  options,
  value,
  disabled = false,
  onValueChange,
}: {
  label: string;
  labelShown?: boolean;
  options: readonly RadioOption<V>[];
  value: V;
  disabled?: boolean;
  onValueChange: (value: V) => void;
}) {
  const id = useId();
  const labelId = useId();
  const byValue = new Map(options.map((option) => [option.value as string, option.value]));
  const group = (
    <KitRadioGroup
      {...(labelShown ? { "aria-labelledby": labelId } : { "aria-label": label })}
      value={value}
      disabled={disabled}
      onValueChange={(next: string | null) => {
        const picked = next === null ? undefined : byValue.get(next);
        if (picked !== undefined) {
          onValueChange(picked);
        }
      }}
    >
      {options.map((option) => (
        <RadioRow key={option.value} option={option} noteId={`${id}-${option.value}`} />
      ))}
    </KitRadioGroup>
  );
  return labelShown ? (
    <div className="flex flex-col gap-1.5">
      <span id={labelId} className="text-small font-strong text-muted">
        {label}
      </span>
      {group}
    </div>
  ) : (
    group
  );
}

export type RadioCard<V extends string> = { value: V; label: string; mark: ReactNode };

const card =
  "flex min-h-14 items-center rounded-card bg-lift-content px-3 py-2.5 text-body font-strong text-text ring-1 ring-line ring-inset transition-[background-color,box-shadow] duration-(--t-state) ease-kit select-none hover:bg-hover has-data-checked:ring-2 has-data-checked:ring-text motion-reduce:transition-none";

/** Radio cards: each option its mark and name, three columns from a 448px container and two below. */
export function RadioCards<V extends string>({
  label,
  options,
  value,
  onValueChange,
}: {
  label: string;
  options: readonly RadioCard<V>[];
  value: V;
  onValueChange: (value: V) => void;
}) {
  const byValue = new Map(options.map((option) => [option.value as string, option.value]));
  return (
    <div className="@container">
      <KitRadioGroup
        aria-label={label}
        value={value}
        onValueChange={(next: string | null) => {
          const picked = next === null ? undefined : byValue.get(next);
          if (picked !== undefined) {
            onValueChange(picked);
          }
        }}
        className="grid grid-cols-2 gap-2 @md:grid-cols-3"
      >
        {options.map((option) => (
          <div key={option.value} className={card}>
            <Radio value={option.value}>
              <span className="flex min-w-0 items-center gap-3">
                {option.mark}
                <span className="min-w-0">{option.label}</span>
              </span>
            </Radio>
          </div>
        ))}
      </KitRadioGroup>
    </div>
  );
}
