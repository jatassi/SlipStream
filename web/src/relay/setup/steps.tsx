import type { CertificatesCertificate, ReachabilityRelaySetup } from "../../api/gen/model";
import type { GuidedStep } from "../../ui/guided-steps";
import { AddressStep } from "./address-step";
import { CertificateStep } from "./certificate-step";
import { DnsStep } from "./dns-step";
import { ExposuresStep } from "./exposures-step";
import type { SetupMode } from "./mode";
import { PlexStep } from "./plex-step";
import { RoleStep } from "./role-step";
import { ServerStep } from "./server-step";

export type Walk = {
  readonly setup: ReachabilityRelaySetup;
  readonly cert: CertificatesCertificate | undefined;
  readonly mode: SetupMode;
  readonly picked: string | undefined;
  readonly onPick: (nodeId: string) => void;
  /** This dialog applied the Relaying change, which a replace can't read from the board alone. */
  readonly moved: boolean;
  readonly onMoved: () => void;
};

export const portalRelayed = (setup: ReachabilityRelaySetup) =>
  setup.exposures.some(({ kind, relayed }) => kind === "ui-portal" && relayed);

/** The servers step 1 offers: in a replace, every one but the Relay Node. */
const choicesOf = ({ setup, mode }: Walk) =>
  mode === "replace"
    ? setup.candidates.filter(({ nodeId }) => nodeId !== setup.holder?.nodeId)
    : setup.candidates;

const assignedIn = ({ setup, mode, moved }: Walk) =>
  mode === "set-up" ? setup.holder !== null : moved || setup.draining !== null;

/** Steps 1 to 3: the server, its Role with every port listening, and what goes through it. */
function relaySteps(walk: Walk): GuidedStep[] {
  const { setup, mode, picked, onPick, moved, onMoved } = walk;
  const choices = choicesOf(walk);
  const chosen = choices.find(({ nodeId }) => nodeId === picked) ?? choices[0];
  const assigned = assignedIn(walk);
  return [
    {
      label: mode === "set-up" ? "Choose the server it runs on" : "Choose the new server",
      done: assigned || choices.length > 0,
      children: <ServerStep setup={setup} choices={choices} chosen={chosen} onPick={onPick} />,
    },
    {
      label: mode === "set-up" ? "Give it the Relaying Role" : "Move the Relaying Role to it",
      done:
        assigned &&
        setup.holder?.standing === "online" &&
        setup.listeners.every(({ bound }) => bound),
      children: (
        <RoleStep setup={setup} mode={mode} chosen={chosen} moved={moved} onMoved={onMoved} />
      ),
    },
    {
      label: "Choose what goes through it",
      done: setup.exposures.some(({ relayed }) => relayed),
      children: <ExposuresStep exposures={setup.exposures} />,
    },
  ];
}

/** Steps 4 and 5, for the UI and portal: the name's records and its certificate. */
function nameSteps({ setup, cert }: Walk): GuidedStep[] {
  const name = cert?.name ?? "";
  return [
    {
      label: "Set the name's DNS records",
      done: setup.dns?.verdict === "only",
      children: <DnsStep setup={setup} name={name} />,
    },
    {
      label: "Get the certificate",
      done: cert?.stage === "valid" && name !== "",
      children: cert !== undefined && <CertificateStep cert={cert} />,
    },
  ];
}

/** Every step the setup needs, Done last once the others are. */
export function stepsOf(walk: Walk): GuidedStep[] {
  const { setup } = walk;
  const portal = portalRelayed(setup);
  const { offer, current } = setup.address;
  const steps = [
    ...relaySteps(walk),
    ...(portal ? nameSteps(walk) : []),
    ...(setup.plex.length > 0
      ? [
          {
            label: "Add it to Plex",
            done: setup.plex.every(({ listed }) => listed),
            children: <PlexStep plex={setup.plex} relay={setup.holder?.name} />,
          },
        ]
      : []),
    ...(portal
      ? [
          {
            label: "Use the name as your Address",
            done: offer !== undefined && current === offer,
            children: <AddressStep address={setup.address} />,
          },
        ]
      : []),
  ];
  return [
    ...steps,
    {
      label: "Done",
      done: steps.every(({ done }) => done === true),
      children: (
        <p className="text-muted">{setup.status.parts.map(({ text }) => text).join(" · ")}</p>
      ),
    },
  ];
}
