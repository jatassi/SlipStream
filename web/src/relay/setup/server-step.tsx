import type {
  NodesNode,
  ReachabilityRelayCandidate,
  ReachabilityRelaySetup,
} from "../../api/gen/model";
import { useListNodesSuspense } from "../../api/gen/query/nodes/nodes";
import { RadioGroup } from "../../ui/radio";
import { Vps } from "./vps";

/**
 * What limits a server as a Relay Node beyond what SlipStream reports: an
 * install that runs only while someone is signed in, and a server at home,
 * which shares the Controller's public address and needs the router's ports.
 */
export function caveatsOf(
  candidate: ReachabilityRelayCandidate,
  candidates: readonly ReachabilityRelayCandidate[],
  nodes: readonly NodesNode[],
): string[] {
  const node = nodes.find(({ id }) => id === candidate.nodeId);
  const controller = nodes.find(({ self }) => self);
  const home = candidates.find(({ nodeId }) => nodeId === controller?.id)?.public4;
  return [
    ...candidate.caveats,
    ...(node?.link.build?.installKind === "msi"
      ? ["It forwards connections only while someone is signed in on it."]
      : []),
    ...(home === candidate.public4
      ? [
          `Forward port 443 and each public port on your router to ${candidate.name}, and allow them in its firewall.`,
        ]
      : []),
  ];
}

function Candidates({
  choices,
  chosen,
  onPick,
}: {
  choices: readonly ReachabilityRelayCandidate[];
  chosen: ReachabilityRelayCandidate | undefined;
  onPick: (nodeId: string) => void;
}) {
  const { nodes } = useListNodesSuspense().data;
  return (
    <RadioGroup
      label="Server"
      value={chosen?.nodeId ?? ""}
      onValueChange={onPick}
      options={choices.map((candidate) => {
        const caveats = caveatsOf(candidate, choices, nodes);
        return {
          value: candidate.nodeId,
          label: `${candidate.name} · ${candidate.public4}`,
          ...(caveats.length > 0 && { description: caveats.join(" ") }),
        };
      })}
    />
  );
}

/** Step 1: a paired server with a public IPv4 address, or a VPS to rent, install and pair. */
export function ServerStep({
  setup,
  choices,
  chosen,
  onPick,
}: {
  setup: ReachabilityRelaySetup;
  choices: readonly ReachabilityRelayCandidate[];
  chosen: ReachabilityRelayCandidate | undefined;
  onPick: (nodeId: string) => void;
}) {
  return choices.length > 0 ? (
    <Candidates choices={choices} chosen={chosen} onPick={onPick} />
  ) : (
    <Vps askAddress={setup.lead === "node-address"} />
  );
}
