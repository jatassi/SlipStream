import {
  RequestGrantFields,
  draftsOf,
  limitsOf,
  lowerNoun,
} from "../../../accounts/request-limits-field";
import type { IdentityAccountRow, RequestsMemberLimit } from "../../../api/gen/model";
import {
  updateMemberRequests,
  useGetMemberRequestsSuspense,
} from "../../../api/gen/query/requests/requests";
import { countWords, nounOf } from "../../../format";
import { submitErrors, useAppForm } from "../../../ui/form";
import { Section } from "../../../ui/section";

/** This week's use of one type's limit: "2 of 5 movies this week". */
function weekWords({ used, limit, noun }: RequestsMemberLimit): string {
  const words = lowerNoun(noun);
  if (limit === null) {
    return `${countWords(used, words)} this week, with no limit`;
  }
  return limit === 0
    ? `Each ${words.one} Request waits for an Admin`
    : `${used} of ${limit} ${nounOf(limit, words)} this week`;
}

function useMemberForm(account: IdentityAccountRow) {
  const member = useGetMemberRequestsSuspense(account.id).data;
  const overrides = member.types.flatMap(({ contentType, override }) =>
    override === null ? [] : [{ contentType, weekly: override.weekly }],
  );
  const form = useAppForm({
    defaultValues: { autoApprove: member.autoApprove, limits: draftsOf(overrides) },
    onSubmit: async ({ value, formApi }) => {
      try {
        await updateMemberRequests(account.id, {
          autoApprove: value.autoApprove,
          limits: limitsOf(value.limits) ?? [],
        });
        formApi.reset(value);
      } catch (error) {
        formApi.setErrorMap({ onSubmit: submitErrors(error) });
      }
    },
  });
  const types = member.types.map((type) => ({
    contentType: type.contentType,
    noun: type.noun,
    default: type.default,
    detail: weekWords(type),
  }));
  return { form, types };
}

function RequestsForm({ account }: { account: IdentityAccountRow }) {
  const { form, types } = useMemberForm(account);
  return (
    <form
      noValidate
      className="flex flex-col items-start gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        void form.handleSubmit();
      }}
    >
      <form.AppForm>
        <RequestGrantFields
          form={form}
          fields={{ autoApprove: "autoApprove", limits: "limits" }}
          types={types}
        />
        <form.FormAlert />
        <form.Subscribe selector={(state) => state.isDefaultValue}>
          {(unchanged) => (unchanged ? null : <form.SubmitButton label="Save" />)}
        </form.Subscribe>
      </form.AppForm>
    </form>
  );
}

/** A Member's auto-approve and Request limits with this week's use. Admins never wait, so their page has none. */
export function Requests({ account }: { account: IdentityAccountRow }) {
  if (account.admin) {
    return null;
  }
  return (
    <Section title="Requests">
      <RequestsForm account={account} />
    </Section>
  );
}
