import { ChoiceSet } from "../indexers/add/families-field";
import { Details } from "../ui/details";
import { Switch } from "../ui/switch";
import type { ConnectionScope, SavedConnection } from "./connection-scope";
import { EventsChoice } from "./events-field";
import { type NodeChoice, ProviderField } from "./provider-field";
import type { ConnectionSheetState } from "./use-connection-sheet";

function Fields({
  sheet,
  nodes,
  saved,
}: {
  sheet: ConnectionSheetState;
  nodes: readonly NodeChoice[];
  saved: SavedConnection | undefined;
}) {
  const { form, provider } = sheet;
  const draw = (details: boolean) =>
    provider.fields
      .filter((field) => field.details === details)
      .map((field) => (
        <ProviderField
          key={field.key}
          form={form}
          field={field}
          nodes={nodes}
          sealed={saved?.sealed.includes(field.key) ?? false}
          shown={saved?.shown[field.key]}
        />
      ));
  const details = draw(true);
  return (
    <>
      {draw(false)}
      {details.length > 0 && (
        <Details fields open={sheet.detailsOpen} onOpenChange={sheet.setDetailsOpen}>
          <div className="mt-2 flex flex-col gap-4">{details}</div>
        </Details>
      )}
    </>
  );
}

type Drawn = Pick<ConnectionScope<SavedConnection>, "kinds" | "fields" | "nodes">;

function Kinds({ sheet, kinds }: { sheet: ConnectionSheetState; kinds: Drawn["kinds"] }) {
  return (
    <sheet.form.Field name="events">
      {(field) =>
        kinds.kind === "groups" ? (
          <EventsChoice
            events={kinds.events}
            chosen={field.state.value}
            errors={field.state.meta.errors}
            onChange={field.handleChange}
          />
        ) : (
          <ChoiceSet
            legend="What to send"
            options={kinds.switches.map(({ kind, label }) => ({ value: kind, label }))}
            chosen={field.state.value}
            errors={field.state.meta.errors}
            onChange={field.handleChange}
          />
        )
      }
    </sheet.form.Field>
  );
}

function Choosing({ sheet, scope }: { sheet: ConnectionSheetState; scope: Drawn }) {
  const { form, provider } = sheet;
  return (
    <>
      <Kinds sheet={sheet} kinds={scope.kinds} />
      {scope.fields.warnings && (
        <form.Field name="warnings">
          {(field) => (
            <div className="flex flex-col gap-1">
              <Switch
                label="Include warnings"
                checked={field.state.value}
                onCheckedChange={field.handleChange}
              />
              <p className="text-small text-muted">Sends Health warnings as well as errors.</p>
            </div>
          )}
        </form.Field>
      )}
      {scope.fields.posters && provider.image !== "none" && (
        <form.Field name="posters">
          {(field) => (
            <div className="flex flex-col gap-1">
              <Switch
                label="Include posters"
                checked={field.state.value}
                onCheckedChange={field.handleChange}
              />
              <p className="text-small text-muted">Adds the poster to each message that has one.</p>
            </div>
          )}
        </form.Field>
      )}
    </>
  );
}

/** The sheet's fields: On, the name, the provider's lead fields, its Details, what to send and the scope's switches. */
export function ConnectionFields({
  sheet,
  scope,
  saved,
}: {
  sheet: ConnectionSheetState;
  scope: Drawn;
  saved: SavedConnection | undefined;
}) {
  const { form } = sheet;
  return (
    <>
      <form.Field name="on">
        {(field) => (
          <div className="flex justify-end">
            <Switch label="On" checked={field.state.value} onCheckedChange={field.handleChange} />
          </div>
        )}
      </form.Field>
      <form.AppField name="name">
        {(field) => (
          <field.TextField
            label="Name"
            autoComplete="off"
            {...(scope.fields.nameNote && {
              description:
                "Tells two connections to the same provider apart, such as Family or My phone.",
            })}
          />
        )}
      </form.AppField>
      <Fields sheet={sheet} nodes={scope.nodes} saved={saved} />
      <Choosing sheet={sheet} scope={scope} />
    </>
  );
}
