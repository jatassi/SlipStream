import { useState } from "react";

import { ResetLinkList } from "../../accounts/reset-link-list";
import type { IntakeResetLinksOutputBody, IntakeRun } from "../../api/gen/model";
import {
  useGetAddressSuspense,
  useGetIdentitySettingsSuspense,
} from "../../api/gen/query/identity/identity";
import { sendIntakeResetLinks } from "../../api/gen/query/intake/intake";
import { useGetMailSettingsSuspense } from "../../api/gen/query/mail/mail";
import { spanWords } from "../../format";
import { amount, counted } from "../../intake/words";
import { AddressForm } from "../../settings/address";
import { TestEmail } from "../../settings/email";
// oxlint-disable-next-line import/max-dependencies -- the report's Reset links issue, send and list them
import { useAttempt } from "../../targets/attempt";
import { Button } from "../../ui/button";
import { SubmitButton } from "../../ui/form";
import { Section } from "../../ui/section";

const people = { one: "person", many: "people" };

function Unissued({ run }: { run: IntakeRun }) {
  const mail = useGetMailSettingsSuspense().data;
  const lifetime = useGetIdentitySettingsSuspense().data.resetLinkLifetime.running;
  const [issued, setIssued] = useState<IntakeResetLinksOutputBody>();
  const send = useAttempt(async () => {
    setIssued(await sendIntakeResetLinks(run.id));
  });
  if (issued !== undefined) {
    return <ResetLinkList issued={issued} />;
  }
  const resumed = run.sent > 0;
  return (
    <>
      <p className="text-small text-muted">
        Each link works for {spanWords(lifetime)}, the Reset link lifetime in Settings. You can send
        again any time.
      </p>
      {mail.host === "" ? (
        <p>Email isn&apos;t set up. Copy each link and send it yourself.</p>
      ) : (
        <TestEmail />
      )}
      {resumed && (
        <output className="text-muted">{`Sent ${amount(run.sent)} of ${amount(run.sent + run.unsent)} emails.`}</output>
      )}
      {(!resumed || run.unsent > 0) && (
        <Button look="primary" busy={send.busy} onClick={send.run}>
          {resumed ? `Send to the ${counted(run.unsent, people)} not sent` : "Send Reset links"}
        </Button>
      )}
      {send.failure}
    </>
  );
}

/** Reset links for the people brought in: the address first when unset, then send, then the list. */
export function V1ResetLinks({ run }: { run: IntakeRun }) {
  const { address } = useGetAddressSuspense().data;
  return (
    <Section title="Reset links">
      <div className="flex flex-col items-start gap-3">
        <p>
          Everyone you brought in needs a link to set a PIN. Send them now, or later from Accounts
          when you stop SlipStream v1.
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
          <Unissued run={run} />
        )}
      </div>
    </Section>
  );
}
