import { useState } from "react";

import { sentenceOf } from "../../api/errors";
import type { NotificationsMyEmail as MyEmail } from "../../api/gen/model";
import { testMyEmail } from "../../api/gen/query/notifications/notifications";
import { statusLine } from "../../notifications/words";
import { TestLine, type TestOutcome } from "../../settings/test-line";
import { Button } from "../../ui/button";
import { useClock } from "../../ui/clock";
import { SignalLine } from "../../ui/signal-line";

/** A failing or paused Email's state line, and a test email that resumes it when it passes. */
export function EmailTrouble({ email }: { email: MyEmail }) {
  const clock = useClock();
  const [outcome, setOutcome] = useState<TestOutcome>();
  const [testing, setTesting] = useState(false);
  const line = statusLine(email, clock);
  const troubled = email.status.shown === "failing" || email.status.shown === "paused";
  if (!troubled || line.level === "plain") {
    return null;
  }
  const test = async () => {
    setTesting(true);
    setOutcome(undefined);
    try {
      await testMyEmail();
      setOutcome({ passed: true, sentence: "The Test passed." });
    } catch (error) {
      setOutcome({ passed: false, sentence: `The Test failed. ${sentenceOf(error)}` });
    } finally {
      setTesting(false);
    }
  };
  return (
    <div className="flex flex-col gap-2">
      <SignalLine tone={line.level}>{line.text}</SignalLine>
      <div>
        <Button busy={testing} onClick={() => void test()}>
          Send a test email
        </Button>
      </div>
      {outcome !== undefined && <TestLine outcome={outcome} />}
    </div>
  );
}
