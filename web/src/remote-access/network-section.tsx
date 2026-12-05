import { useRouter } from "@tanstack/react-router";

import type { ReachabilityNodeNetwork, SettingField as Field } from "../api/gen/model";
import {
  patchNodeNetworkSettings,
  useGetNodeNetworkSettingsSuspense,
  useGetNodeNetworkSuspense,
} from "../api/gen/query/reachability/reachability";
import { useClock } from "../ui/clock";
import { Details } from "../ui/details";
import { SettingField, SettingGroup } from "../ui/setting-field";
import { whenWords } from "../ui/time-words";
import { Addresses, Ports } from "./network-facts";

function Machinery({
  network,
  family,
  onSave,
}: {
  network: ReachabilityNodeNetwork;
  family: Field | undefined;
  onSave: (value: unknown) => Promise<void>;
}) {
  return (
    <Details fields>
      <div className="mt-2 flex flex-col gap-3">
        {family !== undefined && (
          <div className="flex flex-col gap-1">
            <SettingGroup>
              <SettingField field={family} onSave={onSave} />
            </SettingGroup>
            <p className="text-small text-muted">
              The addresses {network.name} uses for its connections to your other Nodes.
            </p>
          </div>
        )}
        <Addresses network={network} />
        <Ports network={network} />
      </div>
    </Details>
  );
}

function Read({ network }: { network: ReachabilityNodeNetwork }) {
  const clock = useClock();
  if (network.now) {
    return null;
  }
  return (
    <p className="text-muted">
      {network.observedAt === null
        ? `SlipStream hasn't read ${network.name}'s network yet.`
        : `${network.name} is offline. This is its network ${whenWords(network.observedAt, "at", clock)}.`}
    </p>
  );
}

function useSave(nodeId: string) {
  const router = useRouter();
  return (key: string) => async (value: unknown) => {
    await patchNodeNetworkSettings(nodeId, { values: { [key]: value } });
    await router.invalidate();
  };
}

const linkFamily = "reachability.linkFamily";
const stableIPv6 = "reachability.stableIPv6";

function noteOf(field: Field, network: ReachabilityNodeNetwork): string | undefined {
  if (field.kind === "switch") {
    return field.description;
  }
  return field.key === stableIPv6 && field.value === null ? network.picked6 : undefined;
}

/**
 * A Node's Network section: how it connects to the internet in no signal
 * colour, its Remote access settings, and under Details the address family
 * of its connections to other Nodes and the machinery SlipStream read.
 */
export function NetworkSection({ nodeId }: { nodeId: string }) {
  const network = useGetNodeNetworkSuspense(nodeId).data;
  const { settings } = useGetNodeNetworkSettingsSuspense(nodeId).data;
  const save = useSave(nodeId);
  const family = settings.find((each) => each.key === linkFamily);
  return (
    <div className="flex max-w-[640px] flex-col gap-4">
      <p className="text-text">{network.line}</p>
      <Read network={network} />
      <SettingGroup>
        {settings
          .filter((each) => each.key !== linkFamily)
          .map((each) => {
            const note = noteOf(each, network);
            return (
              <div key={each.key} className="flex flex-col gap-1">
                <SettingField field={each} onSave={save(each.key)} />
                {note !== undefined && <p className="text-small text-muted">{note}</p>}
              </div>
            );
          })}
      </SettingGroup>
      <Machinery network={network} family={family} onSave={save(linkFamily)} />
    </div>
  );
}
