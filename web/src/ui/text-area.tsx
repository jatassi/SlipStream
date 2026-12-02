import { Field, Textarea } from "@jatassi/kit";
import type { ComponentProps } from "react";

import { dataFont } from "./data";
import { errorText, useFieldContext } from "./form-context";

type AreaProps = Omit<
  ComponentProps<"textarea">,
  "value" | "defaultValue" | "onChange" | "onBlur" | "name" | "children" | "style" | "onSubmit"
>;

/** A text field that takes several lines, such as a pasted file or cookie. */
export function TextArea({
  label,
  description,
  data = false,
  rows = 6,
  ...area
}: AreaProps & {
  label: string;
  description?: string | undefined;
  /** Sets the text in Data, for a value someone pastes or compares, such as YAML. */
  data?: boolean;
}) {
  const field = useFieldContext<string>();
  return (
    <Field label={label} help={description} error={errorText(field.state.meta.errors)}>
      <Textarea
        {...area}
        rows={rows}
        name={field.name}
        value={field.state.value}
        onValueChange={field.handleChange}
        onBlur={field.handleBlur}
        className={`resize-y ${data ? dataFont : ""}`}
      />
    </Field>
  );
}
