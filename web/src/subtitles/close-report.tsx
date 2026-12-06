import { z } from "zod";

import { DialogActions } from "../account/dialog-actions";
import type { SubtitlesSubtitleReport } from "../api/gen/model";
import { closeSubtitleReport } from "../api/gen/query/subtitles/subtitles";
import { Button } from "../ui/button";
import { Dialog, DialogClose } from "../ui/dialog";
import { submitErrors, useAppForm } from "../ui/form";
import { closeTitle, coversWords, noteLabel } from "./report-words";
import { useReportWork } from "./reported-tag";

const closeForm = z.object({
  note: z.string().trim().max(200, "Use 200 characters or fewer."),
});

function CloseForm({ report, onDone }: { report: SubtitlesSubtitleReport; onDone: () => void }) {
  const form = useAppForm({
    defaultValues: { note: "" },
    validators: { onSubmit: closeForm },
    onSubmit: async ({ value, formApi }) => {
      const { note } = closeForm.parse(value);
      try {
        await closeSubtitleReport(report.id, note === "" ? {} : { note });
        onDone();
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
        {report.files > 1 && <p>{coversWords(report.files)}</p>}
        <form.AppField name="note">
          {(field) => (
            <field.TextArea label={noteLabel(report.reporters)} rows={3} maxLength={200} />
          )}
        </form.AppField>
        <form.FormAlert />
        <DialogActions>
          <DialogClose>
            <Button>Cancel</Button>
          </DialogClose>
          <form.SubmitButton label="Close report" />
        </DialogActions>
      </form.AppForm>
    </form>
  );
}

/** Closes a whole report, on every file, with an optional note its Members read. */
export function CloseReportDialog({
  report,
  workId,
  open,
  onOpenChange,
}: {
  report: SubtitlesSubtitleReport;
  workId: string;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const { label } = useReportWork(workId);
  return (
    <Dialog title={closeTitle(report, label)} open={open} onOpenChange={onOpenChange}>
      <CloseForm
        report={report}
        onDone={() => {
          onOpenChange(false);
        }}
      />
    </Dialog>
  );
}
