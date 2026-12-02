import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import type { NodesJoinCode } from "../../api/gen/model";
import { createJoinCode, useListNodesSuspense } from "../../api/gen/query/nodes/nodes";
import { getGetSystemQueryKey, getSystem } from "../../api/gen/query/system/system";
import { AddressContent } from "../../routes/_app/nodes/-add-node/node-address";
import { useCode } from "../../routes/_app/nodes/-add-node/use-code";
import { useAttempt } from "../../targets/attempt";
import { Button } from "../../ui/button";
import { ReadOnlyField } from "../../ui/read-only-field";

const release = "https://github.com/jatassi/SlipStream/releases/download";

/** The deb, rpm and Docker commands that install this version on a VPS and pair it with the code. */
function commandsOf(tag: string, code: string) {
  const v = tag.replace(/^v/u, "");
  const deb = `slipstream_${v}_amd64.deb`;
  const rpm = `slipstream-${v}-1.x86_64.rpm`;
  const join = `sudo -u slipstream slipstream join ${code}`;
  return [
    {
      label: "Debian or Ubuntu",
      value: `curl -LO ${release}/v${v}/${deb} && sudo apt install ./${deb} && ${join}`,
    },
    {
      label: "Fedora, RHEL, Rocky or Alma",
      value: `curl -LO ${release}/v${v}/${rpm} && sudo dnf install ./${rpm} && ${join}`,
    },
    {
      label: "Docker",
      value: `docker run -d --name slipstream --network host -v /srv/slipstream/config:/config -e SLIPSTREAM_JOIN_CODE=${code} ghcr.io/jatassi/slipstream:${v}`,
    },
  ];
}

/** Where the code stands: the Node address form while the Controller can't take connections. */
function Following({
  code,
  askAddress,
  controller,
}: {
  code: NodesJoinCode;
  askAddress: boolean;
  controller: string;
}) {
  const { state } = useCode(code.id, code);
  if (state.kind === "paired") {
    return (
      <p className="text-muted">
        {state.node.name} paired. SlipStream offers it here once it reports its public address.
      </p>
    );
  }
  return askAddress && state.kind === "open" ? (
    <AddressContent id={code.id} controller={controller} dial={state.dial} />
  ) : (
    <p className="text-muted">Waiting for the server to pair…</p>
  );
}

/** A VPS to rent, the commands that install and pair it, and the Node address form when the Controller can't take connections. */
export function Vps({ askAddress }: { askAddress: boolean }) {
  const version = useQuery({
    queryKey: getGetSystemQueryKey(),
    queryFn: ({ signal }) => getSystem({ signal }),
  }).data?.build.version;
  const controller =
    useListNodesSuspense().data.nodes.find(({ self }) => self)?.name ?? "the Controller";
  const [code, setCode] = useState<NodesJoinCode>();
  const mint = useAttempt(async () => {
    setCode(await createJoinCode());
  });
  return (
    <div className="flex flex-col gap-3 text-muted">
      <p>Rent a VPS, a virtual server from a hosting company. It needs:</p>
      <ul className="list-disc pl-5">
        <li>Linux on x86-64 or arm64</li>
        <li>A public IPv4 address</li>
        <li>
          Inbound TCP on port 443, port 8485 and each public port open in the provider&apos;s
          firewall
        </li>
      </ul>
      <p>
        Check how much traffic your plan includes. Each relayed stream crosses the VPS in both
        directions.
      </p>
      {code === undefined ? (
        <div>
          <Button busy={mint.busy} onClick={mint.run}>
            Make a Join Code
          </Button>
        </div>
      ) : (
        <>
          {commandsOf(version ?? "latest", code.code).map(({ label, value }) => (
            <ReadOnlyField
              key={label}
              label={label}
              value={value}
              description="On an arm64 server, use the arm64 or aarch64 file."
            />
          ))}
          <Following code={code} askAddress={askAddress} controller={controller} />
        </>
      )}
      {mint.failure}
    </div>
  );
}
