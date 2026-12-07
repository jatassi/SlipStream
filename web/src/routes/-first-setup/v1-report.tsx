import { usePrefetchQuery } from "@tanstack/react-query";

import type { IntakeRun } from "../../api/gen/model";
import {
  getGetAddressSuspenseQueryOptions,
  getGetIdentitySettingsSuspenseQueryOptions,
} from "../../api/gen/query/identity/identity";
import { getGetMailSettingsSuspenseQueryOptions } from "../../api/gen/query/mail/mail";
import { useListContentTypesSuspense } from "../../api/gen/query/works/works";
import { amount, broughtWords, counted, nounOf } from "../../intake/words";
import { ProgressBar, percentOf } from "../../ui/progress";
import { Section } from "../../ui/section";
import { StepFooter, type StepNav } from "./frame";
import { V1Matching } from "./v1-matching";
// oxlint-disable-next-line import/max-dependencies -- bringing in loads what the report reads
import { V1NextSteps } from "./v1-next-steps";
import { V1ResetLinks } from "./v1-reset-links";
import { V1StaysBehind } from "./v1-rows";

/**
 * A line per kind with how many of its rows came over so far. It loads what
 * the report reads, so the report replaces it without a skeleton.
 */
export function V1BringingIn({ run, nav }: { run: IntakeRun; nav: StepNav }) {
  const types = useListContentTypesSuspense().data.contentTypes;
  usePrefetchQuery(getGetAddressSuspenseQueryOptions());
  usePrefetchQuery(getGetMailSettingsSuspenseQueryOptions());
  usePrefetchQuery(getGetIdentitySettingsSuspenseQueryOptions());
  return (
    <>
      <ul aria-label="Bringing in" className="flex flex-col gap-1">
        {run.kinds.map(({ kind, done, total }) => (
          <li key={kind}>
            Bringing in {amount(done)} of {counted(total, nounOf(kind, types))}
          </li>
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
