import { Input } from "@jatassi/kit";
import { type ClipboardEvent, type KeyboardEvent, useId, useRef } from "react";

import { errorText, useFieldContext } from "./form-context";

export const pinLength = 4;

export type PinInputProps = {
  label: string;
  value: string;
  onValueChange: (value: string) => void;
  autoComplete: "current-password" | "new-password";
  error: string | undefined;
  name?: string;
  autoSubmit?: boolean;
  onComplete?: (value: string) => void;
  keypad?: boolean;
  className?: string;
};

const digitsOf = (text: string) => text.replaceAll(/\D/gu, "");

/** What a box gained: one typed digit beside the one it held, or a whole code filled in. */
const freshDigits = (typed: string, held: string) => {
  const digits = digitsOf(typed);
  return held !== "" && digits.length === 2 ? digits.replace(held, "") : digits;
};

type Entry = Pick<PinInputProps, "value" | "onValueChange" | "onComplete" | "autoSubmit">;

// Typing a digit fills its box and moves on, Backspace empties the last
// filled box and moves back, and a paste or an autofilled code fills the boxes
// from the one it lands in.
function usePinEntry({ value, onValueChange, onComplete, autoSubmit = false }: Entry) {
  const slots = useRef<(HTMLInputElement | null)[]>([]);
  const focus = (slot: number) => {
    slots.current[Math.min(Math.max(slot, 0), pinLength - 1)]?.focus();
  };
  const change = (next: string) => {
    const pin = digitsOf(next).slice(0, pinLength);
    onValueChange(pin);
    focus(pin.length);
    if (pin.length === pinLength && pin !== value) {
      onComplete?.(pin);
      if (autoSubmit) {
        slots.current[0]?.form?.requestSubmit();
      }
    }
  };
  return {
    attach: (slot: number) => (element: HTMLInputElement | null) => {
      slots.current[slot] = element;
    },
    type: (slot: number, typed: string) => {
      const fresh = freshDigits(typed, value.charAt(slot));
      if (fresh !== "") {
        change(value.slice(0, slot) + fresh + value.slice(slot + fresh.length));
      }
    },
    back: (slot: number) => (event: KeyboardEvent<HTMLInputElement>) => {
      if (event.key !== "Backspace") {
        return;
      }
      event.preventDefault();
      const at = slot < value.length ? slot : value.length - 1;
      if (at >= 0) {
        onValueChange(value.slice(0, at) + value.slice(at + 1));
        focus(at);
      }
    },
    paste: (event: ClipboardEvent<HTMLInputElement>) => {
      event.preventDefault();
      change(event.clipboardData.getData("text"));
    },
    /** A box past the next empty one sends focus back to it. */
    hold: (slot: number) => () => {
      if (slot > value.length) {
        focus(value.length);
      }
    },
  };
}

// The first box takes the field's label, and each other box names its digit.
function slotNaming(
  {
    id,
    label,
    autoComplete,
    name,
    error,
  }: Pick<PinInputProps, "label" | "autoComplete" | "error"> & {
    id: string;
    name: string | undefined;
  },
  slot: number,
) {
  return {
    ...(slot === 0
      ? { id, autoComplete, ...(name !== undefined && { name }) }
      : { "aria-label": `${label} digit ${slot + 1} of ${pinLength}`, autoComplete: "off" }),
    ...(error !== undefined && { "aria-invalid": true, "aria-describedby": `${id}-error` }),
  };
}

/** Four masked digit boxes that hold one PIN. */
export function PinInput({
  label,
  value,
  onValueChange,
  autoComplete,
  error,
  name,
  autoSubmit = false,
  onComplete,
  keypad = false,
  className = "",
}: PinInputProps) {
  const id = useId();
  const entry = usePinEntry({
    value,
    onValueChange,
    autoSubmit,
    ...(onComplete && { onComplete }),
  });
  return (
    <div className={`flex flex-col gap-1.5 ${className}`}>
      <label htmlFor={id} className="text-small font-strong text-muted">
        {label}
      </label>
      <div className="flex gap-2">
        {Array.from({ length: pinLength }, (_, slot) => (
          <Input
            key={slot}
            ref={entry.attach(slot)}
            {...slotNaming({ id, label, autoComplete, name, error }, slot)}
            inputMode={keypad ? "none" : "numeric"}
            value={value.charAt(slot)}
            onValueChange={(typed: string) => {
              entry.type(slot, typed);
            }}
            onKeyDown={entry.back(slot)}
            onPaste={entry.paste}
            onFocus={entry.hold(slot)}
            className="w-10 text-center tabular-nums [-webkit-text-security:disc]"
          />
        ))}
      </div>
      {error !== undefined && (
        <p id={`${id}-error`} className="text-small text-bad-text">
          {error}
        </p>
      )}
    </div>
  );
}

export function PinField({
  label,
  autoComplete,
  autoSubmit = false,
}: {
  label: string;
  autoComplete: "current-password" | "new-password";
  autoSubmit?: boolean;
}) {
  const field = useFieldContext<string>();
  return (
    <PinInput
      label={label}
      name={field.name}
      value={field.state.value}
      onValueChange={(value) => {
        field.handleChange(value);
      }}
      autoComplete={autoComplete}
      autoSubmit={autoSubmit}
      error={errorText(field.state.meta.errors)}
    />
  );
}
