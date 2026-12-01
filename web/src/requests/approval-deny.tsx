import { z } from "zod";

import { DialogActions } from "../account/dialog-actions";
import type { RequestsDetail } from "../api/gen/model";
import { denyRequest } from "../api/gen/query/requests/requests";
import { Button } from "../ui/button";
import { submitErrors, useAppForm } from "../ui/form";

const denyForm = z.object({
  reason: z.string().trim().min(1, "Enter a reason.").max(200, "Use 200 characters or fewer."),
});

/** The sheet's Deny step, which asks for the reason the requester reads. */
export function DenyForm({
  detail,
  onBack,
  onClose,
}: {
  detail: RequestsDetail;
  onBack: () => void;
  onClose: () => void;
}) {
  const form = useAppForm({
    defaultValues: { reason: "" },
    validators: { onSubmit: denyForm },
    onSubmit: async ({ value, formApi }) => {
      try {
        await denyRequest(detail.id, denyForm.parse(value));
        onClose();
      } catch (error) {
        formApi.setErrorMap({ onSubmit: submitErrors(error) });
      }
    },
  });
  return (
    <form
      noValidate
      className="flex flex-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        void form.handleSubmit();
      }}
    >
      <form.AppForm>
        <p className="text-body text-text">
          {detail.requester === null
            ? "Denying adds nothing to the library."
            : `Denying adds nothing to the library, and ${detail.requester.name} can request it again.`}
        </p>
        <form.AppField name="reason">
          {(field) => <field.TextArea label="Reason" rows={2} />}
        </form.AppField>
        <form.FormAlert />
        <DialogActions>
          <Button onClick={onBack}>Back</Button>
          <form.SubmitButton label="Deny Request" />
        </DialogActions>
      </form.AppForm>
    </form>
  );
}
