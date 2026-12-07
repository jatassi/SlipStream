import type { IntakeRun } from "../../api/gen/model";
import { useListContentTypesSuspense } from "../../api/gen/query/works/works";
import { amount, broughtWords, counted, nounOf, tally } from "../../intake/words";
import { ProgressBar, percentOf } from "../../ui/progress";
import { Section } from "../../ui/section";
import { StepFooter, type StepNav } from "./frame";
import { V1Matching } from "./v1-matching";
import { V1NextSteps } from "./v1-next-steps";
import { V1ResetLinks } from "./v1-reset-links";
import { V1StaysBehind } from "./v1-rows";

/** A line per kind being brought in, and how far execute got. */
export function V1BringingIn({ run, nav }: { run: IntakeRun; nav: StepNav }) {
  const types = useListContentTypesSuspense().data.contentTypes;
  const brought = [...tally(run.counts, "bring")];
  return (
    <>
      <ul aria-label="Bringing in" className="flex flex-col gap-1">
        {brought.map(([kind, n]) => (
          <li key={kind}>Bringing in {counted(n, nounOf(kind, types))}</li>
        ))}
      </ul>
      {run.progress !== undefined && (
        <ProgressBar
          label={`Bringing in ${amount(run.progress.done)} of ${amount(run.progress.total)}`}
          value={percentOf(run.progress.done, run.progress.total, 0)}
          motion="live"
        />
      )}
      <p>You can leave this page.</p>
      <StepFooter nav={nav} primary={false} />
    </>
  );
}

/** What came over, the Reset links, how matching goes, what's next and what stayed behind. */
export function V1Report({ run, nav }: { run: IntakeRun; nav: StepNav }) {
  const types = useListContentTypesSuspense().data.contentTypes;
  return (
    <>
      <p>{broughtWords(run.counts, types)}</p>
      <V1ResetLinks run={run} />
      <V1Matching run={run} />
      <Section title="Next steps">
        <V1NextSteps run={run} />
      </Section>
      <V1StaysBehind run={run} />
      <StepFooter nav={nav} skippable={false} />
    </>
  );
}
