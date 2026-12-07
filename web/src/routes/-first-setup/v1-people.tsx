import { useSuspenseQuery } from "@tanstack/react-query";

import { isApiError } from "../../api/errors";
import type { IntakePerson, IntakeRun, PatchIntakeRunInputBody } from "../../api/gen/model";
import { sessionQuery } from "../../session/session";
import { Checkbox } from "../../ui/checkbox";
import { useAppForm } from "../../ui/form";
import { Section } from "../../ui/section";
import { type Column, Table } from "../../ui/table";
import { Failure, type Patch, useSaving } from "./v1-saving";

/** The signed-in Admin's own email, which the row marked This is you keeps. */
function YourEmail() {
  return <span>{useSuspenseQuery(sessionQuery).data?.account.email}</span>;
}

/** A person's email, saved as it is left; a refusal shows under it. */
function EmailCell({ person, patch }: { person: IntakePerson; patch: Patch }) {
  const form = useAppForm({
    defaultValues: { email: person.email },
    onSubmit: async ({ value, formApi }) => {
      try {
        await patch({ people: [{ id: person.id, email: value.email.trim() }] });
      } catch (error) {
        if (!isApiError(error)) {
          throw error;
        }
        formApi.setErrorMap({ onSubmit: { fields: { email: error.detail ?? error.title } } });
      }
    },
  });
  if (person.you) {
    return <YourEmail />;
  }
  return (
    <form
      noValidate
      onSubmit={(event) => {
        event.preventDefault();
        void form.handleSubmit();
      }}
    >
      <form.AppField
        name="email"
        listeners={{
          onBlur: ({ value }) => {
            if (value.trim() !== person.email) {
              void form.handleSubmit();
            }
          },
        }}
      >
        {(field) => (
          <field.TextField
            label={`Email for ${person.username}`}
            labelHidden
            type="email"
            autoComplete="off"
            spellCheck={false}
          />
        )}
      </form.AppField>
    </form>
  );
}

function RoleCell({
  person,
  save,
}: {
  person: IntakePerson;
  save: (body: PatchIntakeRunInputBody) => void;
}) {
  return (
    <span className="flex flex-col gap-1">
      <span>{person.admin ? "Admin" : "Member"}</span>
      {person.disabled && <span className="text-small text-muted">Disabled in SlipStream v1</span>}
      {person.admin && (
        <Checkbox
          label="This is you"
          checked={person.you}
          onCheckedChange={(you) => {
            save({ people: [{ id: person.id, you }] });
          }}
        />
      )}
    </span>
  );
}

function columnsOf(
  patch: Patch,
  save: (body: PatchIntakeRunInputBody) => void,
): [Column<IntakePerson>, ...Column<IntakePerson>[]] {
  return [
    { id: "user", header: "SlipStream v1 user", cell: (person) => person.username },
    {
      id: "email",
      header: "Email",
      cell: (person) => (
        <EmailCell key={`${person.id} ${person.you}`} person={person} patch={patch} />
      ),
    },
    { id: "role", header: "Role", cell: (person) => <RoleCell person={person} save={save} /> },
  ];
}

/** Each v1 user with the email their Account gets, and which admin row is the Admin choosing. */
export function V1People({ run, patch }: { run: IntakeRun; patch: Patch }) {
  const { failure, save } = useSaving(patch);
  if (run.people.length === 0) {
    return null;
  }
  return (
    <Section title="People">
      <Table
        label="People"
        rows={run.people}
        rowKey={(person) => String(person.id)}
        stackBelow={560}
        columns={columnsOf(patch, (body) => void save(body))}
      />
      <p className="text-small text-muted">
        People without an email come over and can&apos;t sign in until you add one.
      </p>
      <Failure failure={failure} />
    </Section>
  );
}
