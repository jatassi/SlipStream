import { z } from "zod";

import { denyRequests } from "../api/gen/query/requests/requests";
import { countWords } from "../format";
import { Button } from "../ui/button";
import { Dialog } from "../ui/dialog";
import { submitErrors, useAppForm } from "../ui/form";
import { toast } from "../ui/toast";
import { batchFailed, batchWords } from "./words";

const denyForm = z.object({
  reason: z
    .string()
    .trim()
    .min(1, "Say why, for the requester to read.")
    .max(200, "Use 200 characters or fewer."),
});

/** The reason form: one reason, sent with every id, then a toast of how each went. */
function useDenyForm(ids: readonly string[], onDenied: () => void) {
  return useAppForm({
    defaultValues: { reason: "" },
    validators: { onSubmit: denyForm },
    onSubmit: async ({ value, formApi }) => {
      try {
        const { results } = await denyRequests({
          ids: [...ids],
          reason: denyForm.parse(value).reason,
        });
        toast(batchWords("deny", results), {
          kind: batchFailed("deny", results) ? "fail" : "done",
        });
        formApi.reset();
        onDenied();
      } catch (error) {
        formApi.setErrorMap({ onSubmit: submitErrors(error, { invalid: "reason" }) });
      }
    },
  });
}

const requests = { one: "Request", many: "Requests" } as const;

function DenyFields({
  form,
  many,
  onCancel,
}: {
  form: ReturnType<typeof useDenyForm>;
  many: boolean;
  onCancel: () => void;
}) {
  return (
    <form.AppForm>
      <form.AppField name="reason">
        {(field) => (
          <field.TextArea
            label="Reason"
            rows={3}
            description={many ? "Each requester reads this." : "The requester reads this."}
          />
        )}
      </form.AppField>
      <form.FormAlert />
      <div className="flex flex-wrap justify-end gap-2">
        <Button onClick={onCancel}>Cancel</Button>
        <form.SubmitButton label="Deny" />
      </div>
    </form.AppForm>
  );
}

/** Denies one Request or many with one reason the requesters read. */
export function DenyDialog({
  ids,
  onClose,
  onDenied,
}: {
  /** The Requests to deny; none keeps the dialog closed. */
  ids: readonly string[];
  onClose: () => void;
  onDenied: () => void;
}) {
  const form = useDenyForm(ids, onDenied);
  const close = () => {
    form.reset();
    onClose();
  };
  return (
    <Dialog
      title={ids.length === 1 ? "Deny this Request" : `Deny ${countWords(ids.length, requests)}`}
      open={ids.length > 0}
      onOpenChange={(open) => {
        if (!open) {
          close();
        }
      }}
    >
      <form
        noValidate
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          void form.handleSubmit();
        }}
      >
        <DenyFields form={form} many={ids.length > 1} onCancel={close} />
      </form>
    </Dialog>
  );
}
