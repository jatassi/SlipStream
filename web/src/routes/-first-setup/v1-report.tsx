import type { IntakeRun } from "../../api/gen/model";
import {
  useGetAddressSuspense,
  useGetIdentitySettingsSuspense,
} from "../../api/gen/query/identity/identity";
import { sendIntakeResetLinks } from "../../api/gen/query/intake/intake";
import { useGetMailSettingsSuspense } from "../../api/gen/query/mail/mail";
import { useListContentTypesSuspense } from "../../api/gen/query/works/works";
import { spanWords } from "../../format";
import { amount, broughtWords, counted, nounOf, tally } from "../../intake/words";
import { AddressForm } from "../../settings/address";
import { TestEmail } from "../../settings/email";
import { useAttempt } from "../../targets/attempt";
// oxlint-disable-next-line import/max-dependencies -- the report gathers what the Admin does next
import { listed } from "../../targets/words";
import { Button } from "../../ui/button";
import { SubmitButton } from "../../ui/form";
import { ProgressBar, percentOf } from "../../ui/progress";
import { Section } from "../../ui/section";
import { enabledTypes } from "../../works/fields";
import { StepFooter, type StepNav } from "./frame";
import { V1NextSteps } from "./v1-next-steps";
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

function ResetLinks({ run }: { run: IntakeRun }) {
  const { address } = useGetAddressSuspense().data;
  const mail = useGetMailSettingsSuspense().data;
  const lifetime = useGetIdentitySettingsSuspense().data.resetLinkLifetime.running;
  const send = useAttempt(() => sendIntakeResetLinks(run.id));
  return (
    <Section title="Reset links">
      <div className="flex flex-col items-start gap-3">
        <p>
          Everyone you brought in needs a link to set a PIN. Send them now, or later from Accounts
          when you stop SlipStream v1.
        </p>
        <p className="text-small text-muted">
          Each link works for {spanWords(lifetime)}, the Reset link lifetime in Settings. You can
          send again any time.
        </p>
        {address === "" ? (
          <>
            <p>
              Reset links need SlipStream&apos;s address. Enter the address people use to reach it.
            </p>
            <AddressForm onSaved={() => Promise.resolve()}>
              <SubmitButton label="Save" />
            </AddressForm>
          </>
        ) : (
          <>
            {mail.host === "" ? (
              <p>Email isn&apos;t set up. Copy each link and send it yourself.</p>
            ) : (
              <TestEmail />
            )}
            <Button look="primary" busy={send.busy} onClick={send.run}>
              Send Reset links
            </Button>
            {send.failure}
          </>
        )}
      </div>
    </Section>
  );
}

/** What came over, the Reset links, how matching goes, what's next and what stayed behind. */
export function V1Report({ run, nav }: { run: IntakeRun; nav: StepNav }) {
  const types = useListContentTypesSuspense().data.contentTypes;
  const kinds = listed(enabledTypes(types).map((type) => type.work.many.toLowerCase()));
  return (
    <>
      <p>{broughtWords(run.counts, types)}</p>
      <ResetLinks run={run} />
      <Section title="Matching files">
        <p>
          Automatic searches for a root&apos;s {kinds} wait until its files are matched. A large
          library can take a few hours.
        </p>
      </Section>
      <Section title="Next steps">
        <V1NextSteps run={run} />
      </Section>
      <V1StaysBehind run={run} />
      <StepFooter nav={nav} skippable={false} />
    </>
  );
}
