import type { ReactNode } from "react";
import { z } from "zod";

import { Button } from "../../ui/button";
import { Dialog } from "../../ui/dialog";
import { useAppForm } from "../../ui/form";

const noteForm = z.object({
  note: z.string().trim().max(200, "Use 200 characters or fewer."),
});

/** A Request's optional note for the Admins, 200 characters at most, handed over trimmed. */
export function useNoteForm(onNote: (note: string) => Promise<boolean>) {
  return useAppForm({
    defaultValues: { note: "" },
    validators: { onSubmit: noteForm },
    onSubmit: async ({ value, formApi }) => {
      if (await onNote(noteForm.parse(value).note)) {
        formApi.reset();
      }
    },
  });
}

export type NoteForm = ReturnType<typeof useNoteForm>;

/** The note's field, in a form that submits on Enter. */
export function NoteField({ form, children }: { form: NoteForm; children?: ReactNode }) {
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
        <form.AppField name="note">
          {(field) => <field.TextArea label="Note for the Admins" rows={3} maxLength={200} />}
        </form.AppField>
        {children}
      </form.AppForm>
    </form>
  );
}

/** A one-Item Work's Request with a note for the Admins, such as which cut. */
export function NoteDialog({
  open,
  onOpenChange,
  words,
  onRequest,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  /** The submit's words, "Request" or "Request for when it's out". */
  words: string;
  onRequest: (note: string) => Promise<boolean>;
}) {
  const form = useNoteForm(async (note) => {
    await onRequest(note);
    onOpenChange(false);
    return true;
  });
  return (
    <Dialog title="Add a note" open={open} onOpenChange={onOpenChange}>
      <NoteField form={form}>
        <div className="flex flex-wrap justify-end gap-2">
          <Button
            onClick={() => {
              onOpenChange(false);
            }}
          >
            Cancel
          </Button>
          <form.SubmitButton label={words} />
        </div>
      </NoteField>
    </Dialog>
  );
}
