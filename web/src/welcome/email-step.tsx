import { useState } from "react";

import { sentenceOf } from "../api/errors";
import {
  editMyEmail,
  useListMyConnectionsSuspense,
} from "../api/gen/query/notifications/notifications";
import { useAccount } from "../session/session";
import { Button } from "../ui/button";
import { Switch } from "../ui/switch";
import { toast } from "../ui/toast";
import { StepActions, StepHead } from "./frame";
import type { WelcomeStepProps } from "./steps";

/** Joining's email row: one switch for the built-in Email, written with the switches that start on, or none. */
export function EmailStep({ next, ahead }: WelcomeStepProps) {
  const { email } = useAccount();
  const { switches } = useListMyConnectionsSuspense().data;
  const [on, setOn] = useState(true);
  const [busy, setBusy] = useState(false);
  const save = async () => {
    setBusy(true);
    const events = on ? switches.filter((each) => each.on).map((each) => each.kind) : [];
    try {
      await editMyEmail({ events });
    } catch (error) {
      setBusy(false);
      toast(sentenceOf(error), { kind: "fail" });
      return;
    }
    next();
  };
  return (
    <>
      <StepHead title="Hear about your Requests" />
      <div className="text-text">
        <Switch label={`Email me at ${email}`} checked={on} onCheckedChange={setOn} />
      </div>
      <StepActions>
        <Button look="primary" busy={busy} onClick={() => void save()}>
          Next: {ahead}
        </Button>
      </StepActions>
    </>
  );
}
