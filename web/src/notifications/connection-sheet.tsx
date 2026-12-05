import { useState } from "react";

import type { NotificationsProvider as Provider } from "../api/gen/model";
import { TestLine } from "../settings/test-line";
import { Button } from "../ui/button";
import { Dialog } from "../ui/dialog";
import { ConnectionFields } from "./connection-fields";
import type { ConnectionScope, Opened, SavedConnection } from "./connection-scope";
import { ProviderStep } from "./provider-step";
import { useConnectionSheet } from "./use-connection-sheet";

function ConnectionForm<S extends SavedConnection>({
  scope,
  opened,
  onDone,
}: {
  scope: ConnectionScope<S>;
  opened: Opened<S>;
  onDone: () => void;
}) {
  const sheet = useConnectionSheet(scope, opened, onDone);
  const { form } = sheet;
  return (
    <form
      noValidate
      className="flex flex-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        void form.handleSubmit();
      }}
    >
      <form.AppForm>
        <ConnectionFields
          sheet={sheet}
          scope={scope}
          saved={opened.kind === "edit" ? opened.saved : undefined}
        />
        {sheet.outcome !== undefined && <TestLine outcome={sheet.outcome} />}
        <form.FormAlert />
        <div className="flex flex-wrap justify-end gap-2">
          <Button onClick={onDone}>Cancel</Button>
          <Button busy={sheet.testing} onClick={() => void sheet.test()}>
            Test
          </Button>
          <form.SubmitButton label="Save" />
        </div>
      </form.AppForm>
    </form>
  );
}

/** Adds a connection: the provider first, then its fields. A Dialog, a bottom sheet on phone. */
export function AddConnectionButton<S extends SavedConnection>({
  scope,
}: {
  scope: ConnectionScope<S>;
}) {
  const [open, setOpen] = useState(false);
  const [provider, setProvider] = useState<Provider>();
  const openChange = (next: boolean) => {
    setOpen(next);
    setProvider(undefined);
  };
  return (
    <>
      <Button
        size="small"
        onClick={() => {
          openChange(true);
        }}
      >
        Add a connection
      </Button>
      <Dialog
        title={provider === undefined ? "Add a connection" : `Add ${provider.label}`}
        size={680}
        open={open}
        onOpenChange={openChange}
      >
        {provider === undefined ? (
          <ProviderStep providers={scope.providers} onNext={setProvider} />
        ) : (
          <ConnectionForm
            scope={scope}
            opened={{ kind: "add", provider }}
            onDone={() => {
              openChange(false);
            }}
          />
        )}
      </Dialog>
    </>
  );
}

/** Edits a saved connection in the same sheet. */
export function EditConnectionButton<S extends SavedConnection>({
  scope,
  saved,
  provider,
}: {
  scope: ConnectionScope<S>;
  saved: S;
  provider: Provider;
}) {
  const [open, setOpen] = useState(false);
  const label = scope.label(provider, saved.name);
  return (
    <>
      <Button
        size="small"
        aria-label={`Edit ${label}`}
        onClick={() => {
          setOpen(true);
        }}
      >
        Edit
      </Button>
      <Dialog title={`Edit ${label}`} size={680} open={open} onOpenChange={setOpen}>
        <ConnectionForm
          scope={scope}
          opened={{ kind: "edit", saved, provider }}
          onDone={() => {
            setOpen(false);
          }}
        />
      </Dialog>
    </>
  );
}
