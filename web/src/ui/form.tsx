import { createFormHook } from "@tanstack/react-form";

import { Button } from "./button";
import { FormAlert } from "./form-alert";
import { fieldContext, formContext, useFormContext } from "./form-context";
import { PinField } from "./pin-field";
import { NewPinPad, PinPad } from "./pin-pad";
import { SecretField } from "./secret-field";
import { TextArea } from "./text-area";
import { TextField } from "./text-field";

export function SubmitButton({ label }: { label: string }) {
  const form = useFormContext();
  return (
    <form.Subscribe selector={(state) => state.isSubmitting}>
      {(submitting) => (
        <Button type="submit" look="primary" busy={submitting}>
          {label}
        </Button>
      )}
    </form.Subscribe>
  );
}

export { submitErrors } from "./form-context";

const hook = createFormHook({
  fieldContext,
  formContext,
  fieldComponents: { TextField, TextArea, SecretField, PinField, PinPad, NewPinPad },
  formComponents: { SubmitButton, FormAlert },
});

export const { withFieldGroup } = hook;

/** A form whose submit errors, the server's included, clear once any field changes, so the next submit sends. */
export const useAppForm: typeof hook.useAppForm = (options) =>
  hook.useAppForm({
    ...options,
    listeners: {
      ...options.listeners,
      onChange: (change) => {
        change.formApi.setErrorMap({ onSubmit: { fields: {} } });
        options.listeners?.onChange?.(change);
      },
    },
  });
