import { useSuspenseQuery } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";
import { z } from "zod";

import { isProblem } from "../../api/errors";
import type {
  SubtitlesMemberSubtitleItem,
  SubtitlesMemberSubtitleLanguage,
} from "../../api/gen/model";
import { reportSubtitles } from "../../api/gen/query/subtitles/subtitles";
import { wantLabel } from "../../subtitles/work-words";
import { Button } from "../../ui/button";
import { useClock } from "../../ui/clock";
import { Dialog } from "../../ui/dialog";
// oxlint-disable-next-line import/max-dependencies -- the form draws its fields, the limit alert, and a dialog or a phone sheet
import { submitErrors, useAppForm } from "../../ui/form";
import { RadioGroup } from "../../ui/radio";
import { Sheet } from "../../ui/sheet";
import { useShell } from "../../ui/shell-context";
import { SignalLine } from "../../ui/signal-line";
import { whenWords } from "../../ui/time-words";
import { memberStatus } from "../context";
import {
  type Problem,
  type Refusal,
  type ReportForm,
  languageKey,
  problems,
  reportForm,
} from "./report-form";
import { problemLabel, reportOneWords } from "./report-words";

/** What a report is about: the Work, its Item, and the episode's name under the title. */
export type ReportTarget = {
  contentType: string;
  workKey: string;
  item: SubtitlesMemberSubtitleItem;
  /** The Content Type's noun for the Item, lower case: "movie" or "episode". */
  noun: string;
  /** "Episode S02E03 · Hello, Ms. Cobel"; null for a movie. */
  episode: string | null;
};

const reportSchema = z.object({
  language: z.string(),
  problem: z.union([z.enum(problems), z.literal("")]).pipe(z.enum(problems, "Choose a problem.")),
  note: z.string().trim().max(200, "Use 200 characters or fewer."),
});

const limitBody = z.object({ limit: z.number(), resets: z.string() });

function useReportForm(
  target: ReportTarget,
  onRefused: (refusal: Refusal) => void,
  onReported: () => Promise<void>,
) {
  const left = target.item.languages.filter(({ reported }) => !reported);
  const [first] = left;
  const defaultValues: z.input<typeof reportSchema> = {
    language: first === undefined ? "" : languageKey(first),
    problem: "",
    note: "",
  };
  return useAppForm({
    defaultValues,
    validators: { onSubmit: reportSchema },
    onSubmit: async ({ value, formApi }) => {
      const parsed = reportSchema.parse(value);
      const language = left.find((each) => languageKey(each) === parsed.language);
      if (language === undefined) {
        return;
      }
      try {
        await reportSubtitles({
          contentType: target.contentType,
          workKey: target.workKey,
          itemKey: target.item.key,
          language: language.language,
          forced: language.forced,
          problem: parsed.problem,
          ...(parsed.note !== "" && { note: parsed.note }),
        });
        await onReported();
      } catch (error) {
        if (isProblem(error, "report_limit")) {
          onRefused(limitBody.parse(error.body));
        } else {
          formApi.setErrorMap({ onSubmit: submitErrors(error) });
        }
      }
    },
  });
}

type Form = ReturnType<typeof useReportForm>;

function LanguageField({
  form,
  languages,
}: {
  form: Form;
  languages: readonly SubtitlesMemberSubtitleLanguage[];
}) {
  return (
    <form.AppField name="language">
      {(field) => (
        <RadioGroup
          label="Language"
          labelShown
          options={languages.map((language) => ({
            value: languageKey(language),
            label: wantLabel(language),
          }))}
          value={field.state.value}
          onValueChange={field.handleChange}
        />
      )}
    </form.AppField>
  );
}

function ProblemField({ form, noun }: { form: Form; noun: string }) {
  return (
    <form.AppField name="problem">
      {(field) => {
        const [error] = field.state.meta.errors;
        return (
          <div className="flex flex-col gap-1">
            <RadioGroup<Problem | "">
              label="Problem"
              labelShown
              options={problems.map((each) => ({ value: each, label: problemLabel(each, noun) }))}
              value={field.state.value}
              onValueChange={field.handleChange}
            />
            {error !== undefined && <SignalLine tone="fail">{error.message}</SignalLine>}
          </div>
        );
      }}
    </form.AppField>
  );
}

function LimitAlert({ refusal }: { refusal: Refusal }) {
  const clock = useClock(useSuspenseQuery(memberStatus()).data.zone);
  return (
    <SignalLine tone="fail" announce>
      You&apos;ve used today&apos;s {refusal.limit} subtitle reports. You can report again{" "}
      {whenWords(refusal.resets, "at", clock)}.
    </SignalLine>
  );
}

function Fields({ form, state, noun }: { form: Form; state: ReportForm; noun: string }) {
  if (state.kind === "limit") {
    return <LimitAlert refusal={state} />;
  }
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
        {state.kind === "several" && <LanguageField form={form} languages={state.languages} />}
        <ProblemField form={form} noun={noun} />
        <form.AppField name="note">
          {(field) => <field.TextArea label="Note for the Admins" rows={3} maxLength={200} />}
        </form.AppField>
        <form.FormAlert />
      </form.AppForm>
    </form>
  );
}

/** Report, or Close once the answer was the day's limit. */
function Action({ form, state, onClose }: { form: Form; state: ReportForm; onClose: () => void }) {
  if (state.kind === "limit") {
    return <Button onClick={onClose}>Close</Button>;
  }
  return (
    <form.Subscribe selector={(formState) => formState.isSubmitting}>
      {(submitting) => (
        <Button
          look="primary"
          busy={submitting}
          onClick={() => {
            void form.handleSubmit();
          }}
        >
          Report
        </Button>
      )}
    </form.Subscribe>
  );
}

function Frame({
  title,
  episode,
  open,
  onOpenChange,
  action,
  children,
}: {
  title: string;
  episode: string | null;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  action: ReactNode;
  children: ReactNode;
}) {
  if (useShell() === "phone") {
    return (
      <Sheet
        title={title}
        {...(episode !== null && { description: episode })}
        open={open}
        onOpenChange={onOpenChange}
        foot={action}
      >
        {children}
      </Sheet>
    );
  }
  return (
    <Dialog title={title} open={open} onOpenChange={onOpenChange}>
      {episode !== null && <p className="mb-4 text-muted">{episode}</p>}
      {children}
      <div className="mt-4 flex flex-wrap justify-end gap-2">{action}</div>
    </Dialog>
  );
}

/**
 * The report form: a dialog on desktop, a sheet at its content's height on a
 * phone with Report in its foot. It closes once the report is made and the
 * page has read it again; a `report_limit` answer turns it into the limit
 * alert under the same title.
 */
export function ReportDialog({
  target,
  open,
  onOpenChange,
  reread,
}: {
  target: ReportTarget;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  reread: () => Promise<unknown>;
}) {
  const [refused, setRefused] = useState<Refusal | null>(null);
  const form = useReportForm(target, setRefused, async () => {
    await reread();
    change(false);
  });
  const state = reportForm(target.item, refused);
  const asked = reportForm(target.item, null);
  function change(next: boolean) {
    if (!next) {
      form.reset();
      setRefused(null);
    }
    onOpenChange(next);
  }
  return (
    <Frame
      title={asked.kind === "one" ? reportOneWords(asked.language) : "Report subtitles"}
      episode={target.episode}
      open={open}
      onOpenChange={change}
      action={
        <Action
          form={form}
          state={state}
          onClose={() => {
            change(false);
          }}
        />
      }
    >
      <Fields form={form} state={state} noun={target.noun} />
    </Frame>
  );
}
