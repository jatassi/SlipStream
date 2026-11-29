import { Link } from "@tanstack/react-router";
import { useState } from "react";
import { z } from "zod";

import { isProblem } from "../api/errors";
import type {
  IdentityAccountRow,
  IdentityIssuedSignupLink,
  IdentityServerGrant,
  MediaserversServerView,
} from "../api/gen/model";
import {
  createSignupLink,
  getAddress,
  setAddress,
  useListAccountsSuspense,
} from "../api/gen/query/identity/identity";
import { useListMediaServersSuspense } from "../api/gen/query/mediaservers/mediaservers";
import { submitErrors, useAppForm, withFieldGroup } from "../ui/form";
import { MediaServerChecklist, shownGrants } from "./media-server-checklist";
import {
  type LimitDrafts,
  RequestGrantFields,
  limitsOf,
  useDefaultLimits,
} from "./request-limits-field";

const linkForm = z.object({
  email: z.string().trim().pipe(z.email("Enter an email address")),
  address: z.string().trim(),
  mediaServers: z.array(z.custom<IdentityServerGrant>()),
  autoApprove: z.boolean(),
  limits: z.custom<LimitDrafts>(),
});

const noDrafts: LimitDrafts = {};

function useSignupLinkForm(
  servers: readonly MediaserversServerView[],
  onIssued: (issued: IdentityIssuedSignupLink) => void,
) {
  const [needsAddress, setNeedsAddress] = useState(false);
  const [existing, setExisting] = useState<IdentityAccountRow>();
  const { accounts } = useListAccountsSuspense().data;
  const form = useAppForm({
    defaultValues: {
      email: "",
      address: "",
      mediaServers: shownGrants(servers),
      autoApprove: false,
      limits: noDrafts,
    },
    validators: { onSubmit: linkForm },
    onSubmit: async ({ value, formApi }) => {
      const { email, address, mediaServers, autoApprove, limits } = linkForm.parse(value);
      const requests = { autoApprove, limits: limitsOf(limits) ?? [] };
      setExisting(undefined);
      try {
        if (needsAddress) {
          await setAddress({ address });
          setNeedsAddress(false);
        }
        onIssued(await createSignupLink({ email, mediaServers, requests }));
      } catch (error) {
        if (isProblem(error, "address_unset")) {
          const { suggestedAddress } = await getAddress();
          formApi.setFieldValue("address", suggestedAddress);
          setNeedsAddress(true);
        }
        if (isProblem(error, "account_exists")) {
          const lower = email.toLowerCase();
          setExisting(accounts.find((account) => account.email.toLowerCase() === lower));
        }
        formApi.setErrorMap({
          onSubmit: isProblem(error, "account_exists")
            ? { fields: { email: `${email} already has an Account.` } }
            : submitErrors(error, { address_ip: "address" }),
        });
      }
    },
  });
  return { form, needsAddress, existing };
}

function ExistingAccount({ account }: { account: IdentityAccountRow }) {
  return (
    <p>
      Change their Requests and Media Servers on{" "}
      <Link
        to="/accounts/$accountId"
        params={{ accountId: account.id }}
        className="text-ink-1 underline"
      >
        their Account page
      </Link>
      .
    </p>
  );
}

const AddressField = withFieldGroup({
  defaultValues: { address: "" },
  render: function Address({ group }) {
    return (
      <group.AppField name="address">
        {(field) => (
          <field.TextField
            label="SlipStream's address"
            type="url"
            autoComplete="off"
            spellCheck={false}
            description="Links use this address. It's saved for every link after this one."
          />
        )}
      </group.AppField>
    );
  },
});

export function LinkForm({ onIssued }: { onIssued: (issued: IdentityIssuedSignupLink) => void }) {
  const { servers } = useListMediaServersSuspense().data;
  const types = useDefaultLimits();
  const { form, needsAddress, existing } = useSignupLinkForm(servers, onIssued);
  return (
    <form
      noValidate
      className="flex flex-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        void form.handleSubmit();
      }}
    >
      <p className="text-ink-2">
        The person opens the link to make their own Member Account with a name and a PIN.
      </p>
      <form.AppForm>
        <form.AppField name="email">
          {(field) => <field.TextField label="Email" type="email" autoComplete="off" />}
        </form.AppField>
        {existing !== undefined && <ExistingAccount account={existing} />}
        {needsAddress ? <AddressField form={form} fields={{ address: "address" }} /> : null}
        <form.Field name="mediaServers">
          {(field) => (
            <MediaServerChecklist
              servers={servers}
              value={field.state.value}
              onChange={field.handleChange}
            />
          )}
        </form.Field>
        <fieldset className="flex flex-col gap-4">
          <legend className="mb-2 text-body font-semibold text-ink-2">Requests</legend>
          <RequestGrantFields
            form={form}
            fields={{ autoApprove: "autoApprove", limits: "limits" }}
            types={types}
          />
        </fieldset>
        <form.FormAlert />
        <div className="flex justify-end">
          <form.SubmitButton label="Make the link" />
        </div>
      </form.AppForm>
    </form>
  );
}
