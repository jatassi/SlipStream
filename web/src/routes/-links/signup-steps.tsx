import { createContext, useContext } from "react";
import { z } from "zod";

import { nameField } from "../../account/display-name";
import type { IdentityLiveLink } from "../../api/gen/model";
import { useAppForm } from "../../ui/form";
import { StepActions, StepHead } from "../../welcome/frame";
import type { WelcomeStepProps } from "../../welcome/steps";

declare module "@tanstack/react-router" {
  interface HistoryState {
    /** The name chosen on `/signup`, carried to the PIN, which makes the Account with it. */
    readonly signupName?: string;
  }
}

export type SignupFlow = {
  readonly token: string;
  readonly link: IdentityLiveLink;
  readonly linkDied: () => void;
  /** The name chosen, from the address's history state; a reload may lose it. */
  readonly name: string | undefined;
  /** Moves on from Name with the name chosen. */
  readonly named: (name: string) => void;
};

const SignupContext = createContext<SignupFlow | null>(null);

export const SignupFlowProvider = SignupContext.Provider;

export function useSignupFlow(): SignupFlow {
  const flow = useContext(SignupContext);
  if (flow === null) {
    throw new Error("a signup step draws only inside /signup's live link");
  }
  return flow;
}

/** The Admin's name at the start of a sentence, and inside one. */
export const adminOf = (link: IdentityLiveLink) =>
  link.adminName === undefined
    ? { first: "Your Admin", inside: "your Admin" }
    : { first: link.adminName, inside: link.adminName };

const nameForm = z.object({ displayName: nameField });

export function NameStep({ ahead }: WelcomeStepProps) {
  const flow = useSignupFlow();
  const form = useAppForm({
    defaultValues: { displayName: flow.name ?? "" },
    validators: { onSubmit: nameForm },
    onSubmit: ({ value }) => {
      flow.named(nameForm.parse(value).displayName);
    },
  });
  return (
    <form
      noValidate
      className="flex flex-1 flex-col gap-5"
      onSubmit={(event) => {
        event.preventDefault();
        void form.handleSubmit();
      }}
    >
      <StepHead
        title="What's your name?"
        lead={`${adminOf(flow.link).first} and other Members see this name. You sign in as ${flow.link.email}.`}
      />
      <form.AppForm>
        <form.AppField name="displayName">
          {(field) => <field.TextField label="Your name" autoComplete="name" />}
        </form.AppField>
        <StepActions>
          <form.SubmitButton label={`Next: ${ahead}`} />
        </StepActions>
      </form.AppForm>
    </form>
  );
}
