import { useAddPasskey } from "../account/add-passkey";
import { Button } from "../ui/button";
import { SignalLine } from "../ui/signal-line";
import { StepActions, StepHead } from "./frame";
import type { WelcomeStepProps } from "./steps";

export function PasskeyStep({ next }: WelcomeStepProps) {
  const { busy, failure, add } = useAddPasskey(next);
  return (
    <>
      <StepHead
        title="Sign in faster next time"
        lead="Use your face, fingerprint or screen lock on this device instead of typing your PIN. Your PIN still works everywhere."
      />
      {failure !== undefined && (
        <SignalLine tone="fail" announce>
          {failure}
        </SignalLine>
      )}
      <StepActions>
        <Button look="primary" busy={busy} onClick={() => void add()}>
          Use a passkey
        </Button>
        <Button look="ghost" disabled={busy} onClick={next}>
          Not now
        </Button>
      </StepActions>
    </>
  );
}
