import { useQueryClient } from "@tanstack/react-query";

import { isProblem } from "../../api/errors";
import { useRedeemSignupLink } from "../../api/gen/query/identity/identity";
import { markSignedIn } from "../../session/session";
import { writePref } from "../../shell/prefs";
import { submitErrors, useAppForm } from "../../ui/form";
import { pinLength } from "../../ui/pin-field";
import { StepHead } from "../../welcome/frame";
import type { WelcomeStepProps } from "../../welcome/steps";
import { useSignupFlow } from "./signup-steps";

/** Makes the Account and signs in, then carries on at `/welcome` on the new session. */
export function PinStep({ next }: WelcomeStepProps) {
  const flow = useSignupFlow();
  const queryClient = useQueryClient();
  const join = useRedeemSignupLink();
  const { name } = flow;
  if (name === undefined) {
    throw new Error("the PIN step shows only with the name chosen before it");
  }
  const form = useAppForm({
    defaultValues: { pin: "" },
    onSubmit: async ({ value: { pin }, formApi }) => {
      const data = { displayName: name, pin };
      try {
        markSignedIn(queryClient, await join.mutateAsync({ token: flow.token, data }));
      } catch (error) {
        if (isProblem(error, "link_dead")) {
          flow.linkDied();
          return;
        }
        formApi.setErrorMap({ onSubmit: submitErrors(error) });
        return;
      }
      writePref("signupToken", "");
      next();
    },
  });
  return (
    <form
      noValidate
      className="flex flex-col gap-5"
      onSubmit={(event) => {
        event.preventDefault();
        void form.handleSubmit();
      }}
    >
      <StepHead
        title={`Choose a ${String(pinLength)}-digit PIN`}
        lead="You type it to sign in to SlipStream."
      />
      <form.AppForm>
        <form.AppField name="pin">{(field) => <field.NewPinPad label="PIN" />}</form.AppField>
        <form.FormAlert />
      </form.AppForm>
    </form>
  );
}
