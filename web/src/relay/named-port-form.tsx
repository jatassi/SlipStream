import type { ReactNode } from "react";
import { z } from "zod";

import { isApiError, isProblem } from "../api/errors";
import type { ReachabilityPortChange, ReachabilityPortView } from "../api/gen/model";
import { submitErrors, useAppForm } from "../ui/form";
import { Select } from "../ui/select";

export type NodeChoice = { readonly id: string; readonly name: string };

const transports = [
  { value: "tcp", label: "TCP" },
  { value: "udp", label: "UDP" },
] as const;

const hostPort = /^(?:\[[0-9a-f:.]+\]|[^\s:[\]]+):(\d{1,5})$/iu;

const portForm = z.object({
  transport: z.enum(["tcp", "udp"]),
  publicPort: z
    .string()
    .trim()
    .regex(/^\d+$/u, "Enter a port from 1 to 65535")
    .transform(Number)
    .refine((port) => port >= 1 && port <= 65_535, "Enter a port from 1 to 65535"),
  target: z.string().min(1, "Choose the Node that receives the port"),
  local: z
    .string()
    .trim()
    .refine(
      (local) => local === "" || hostPort.test(local),
      "Enter a host and port, such as 127.0.0.1:25565",
    ),
});

type Values = z.input<typeof portForm>;

function portOf(values: Values): ReachabilityPortChange {
  const { transport, publicPort, target, local } = portForm.parse(values);
  return { transport, publicPort, target, ...(local !== "" && { local }) };
}

/** The API's field locations, for a new Exposure's body or an edit's port. */
const fieldOfLocation = (location: string) => location.replace(/^port\./u, "");

function errorsOf(error: unknown) {
  if (isApiError(error) && isProblem(error, "port_taken")) {
    return { fields: { publicPort: error.detail ?? error.title } };
  }
  const { form, fields } = submitErrors(error);
  return {
    form,
    fields: Object.fromEntries(
      Object.entries(fields).map(([location, message]) => [fieldOfLocation(location), message]),
    ),
  };
}

type Transport = Values["transport"];

function TransportField({
  value,
  onChange,
}: {
  value: Transport;
  onChange: (value: Transport) => void;
}) {
  return (
    <>
      <Select label="Transport" options={transports} value={value} onValueChange={onChange} />
      {value === "udp" && (
        <p className="text-small text-muted">
          Games and voice calls on this port may lag when the connection loses packets.
        </p>
      )}
    </>
  );
}

const defaultsOf = (initial: ReachabilityPortView | undefined, first: NodeChoice): Values => ({
  transport: initial?.transport ?? "tcp",
  publicPort: initial === undefined ? "" : String(initial.publicPort),
  target: initial?.target ?? first.id,
  local: initial?.local ?? "",
});

function NodeField({
  nodes,
  value,
  onChange,
}: {
  nodes: readonly NodeChoice[];
  value: string;
  onChange: (value: string) => void;
}) {
  return (
    <Select
      label="Node"
      options={nodes.map((node) => ({ value: node.id, label: node.name }))}
      value={value}
      onValueChange={onChange}
    />
  );
}

const publicPortField = {
  label: "Public port",
  inputMode: "numeric",
  autoComplete: "off",
  data: true,
  description: "The port players outside your home connect to on the Relay Node.",
} as const;

const localField = {
  label: "Local address",
  autoComplete: "off",
  spellCheck: false,
  data: true,
  description: "Where that Node delivers the port. Left empty, it's 127.0.0.1 and the public port.",
} as const;

type Props = {
  initial?: ReachabilityPortView;
  nodes: readonly [NodeChoice, ...NodeChoice[]];
  save: (port: ReachabilityPortChange) => Promise<unknown>;
  actions: ReactNode;
};

const usePortForm = ({ initial, nodes, save }: Props) =>
  useAppForm({
    defaultValues: defaultsOf(initial, nodes[0]),
    validators: { onSubmit: portForm },
    onSubmit: async ({ value, formApi }) => {
      await save(portOf(value)).catch((error: unknown) => {
        formApi.setErrorMap({ onSubmit: errorsOf(error) });
      });
    },
  });

/**
 * A named port's transport, public port, the Node that receives it and where
 * that Node delivers it. Both the Relay Node setup's "Add a port" and a named
 * port's route menu use it.
 */
export function NamedPortForm(props: Props) {
  const form = usePortForm(props);
  return (
    <form
      noValidate
      className="flex flex-col gap-3"
      onSubmit={(event) => {
        event.preventDefault();
        void form.handleSubmit();
      }}
    >
      <form.AppForm>
        <form.Field name="transport">
          {(field) => <TransportField value={field.state.value} onChange={field.handleChange} />}
        </form.Field>
        <form.AppField name="publicPort">
          {(field) => <field.TextField {...publicPortField} />}
        </form.AppField>
        <form.Field name="target">
          {(field) => (
            <NodeField
              nodes={props.nodes}
              value={field.state.value}
              onChange={field.handleChange}
            />
          )}
        </form.Field>
        <form.AppField name="local">{(field) => <field.TextField {...localField} />}</form.AppField>
        <form.FormAlert />
        {props.actions}
      </form.AppForm>
    </form>
  );
}
