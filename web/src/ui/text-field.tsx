import { Field, Input } from "@jatassi/kit";
import type { ComponentProps, ReactNode } from "react";

import { dataFont } from "./data";
import { errorText, useFieldContext } from "./form-context";

type InputProps = Omit<
  ComponentProps<"input">,
  "value" | "defaultValue" | "onChange" | "onBlur" | "name" | "children" | "style"
>;

export function TextField({
  label,
  format,
  description,
  data = false,
  action,
  labelHidden = false,
  ...input
}: InputProps & {
  label: string;
  /** Keeps the label for screen readers only, where a column header already names the field. */
  labelHidden?: boolean;
  format?: (value: string) => string;
  description?: string | undefined;
  /** Sets the value in Data, for a value someone copies or compares, such as a path. */
  data?: boolean;
  /** A control beside the input that acts on its value, such as Browse. */
  action?: ReactNode;
}) {
  const field = useFieldContext<string>();
  return (
    <Field
      label={labelHidden ? <span className="sr-only">{label}</span> : label}
      help={description}
      error={errorText(field.state.meta.errors)}
    >
      <div className="flex items-center gap-2">
        <Input
          {...input}
          name={field.name}
          value={field.state.value}
          onValueChange={(value: string) => {
            field.handleChange(format === undefined ? value : format(value));
          }}
          onBlur={field.handleBlur}
          className={`min-w-0 flex-1 ${data ? dataFont : ""}`}
        />
        {action}
      </div>
    </Field>
  );
}
