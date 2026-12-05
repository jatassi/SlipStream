import { Fragment } from "react";

import type {
  ReachabilityAddressView,
  ReachabilityGatewayView,
  ReachabilityGatewayViewProtocols6Item,
  ReachabilityListenView,
  ReachabilityMappingView,
  ReachabilityNodeNetwork,
  ReachabilityRuleViewPolicy,
} from "../api/gen/model";
import { useClock } from "../ui/clock";
import { Data } from "../ui/data";
import { Defined } from "../ui/defined";
import { Fact, Facts } from "../ui/facts";
import { whenWords } from "../ui/time-words";
import { addressFlags, familyNames, observedLabels, translations } from "./words";

const policies: { readonly [P in ReachabilityRuleViewPolicy]: string } = {
  allows: "Allows",
  blocks: "Blocks",
  unknown: "SlipStream can't read it",
};

function listenWords(listener: ReachabilityListenView): string {
  const families = (["ipv4", "ipv6"] as const).flatMap((family) => {
    const bound = listener[family];
    if (bound === "no") {
      return [];
    }
    return bound === "yes" ? [familyNames[family]] : [`${familyNames[family]} unknown`];
  });
  return [
    listener.program === "" ? "A program SlipStream can't name" : listener.program,
    families.length === 0 ? "not listening" : families.join(" and "),
    ...(listener.loopback ? ["this machine only"] : []),
  ].join(" · ");
}

const pinholeProtocols: { readonly [P in ReachabilityGatewayViewProtocols6Item]: string } = {
  pcp: "PCP",
  igd2: "UPnP IGDv2",
};

function MappingFact({ mapping }: { mapping: ReachabilityMappingView }) {
  const clock = useClock();
  return (
    <Fact label={`Port ${mapping.external} over ${familyNames[mapping.family]}`}>
      {mapping.addr === undefined ? (
        `Opened to port ${mapping.internal}`
      ) : (
        <>
          Opened to <Data>{mapping.addr}</Data>
        </>
      )}
      {mapping.permanent
        ? ". The router took it only with no end date, so it stays until you delete it on the router."
        : mapping.expires === null
          ? ""
          : ` ${whenWords(mapping.expires, "until", clock)}`}
    </Fact>
  );
}

function Address({ address }: { address: ReachabilityAddressView }) {
  return (
    <>
      <Data>{address.value}</Data>
      {(["temporary", "deprecated"] as const)
        .filter((flag) => address[flag])
        .map((flag) => (
          <Fragment key={flag}>
            {" "}
            <Defined term={addressFlags[flag]}>{(word) => word}</Defined>
          </Fragment>
        ))}
    </>
  );
}

function Router({ gateway }: { gateway: ReachabilityGatewayView }) {
  return (
    <Fact label="Router">
      {gateway.address !== undefined && (
        <>
          <Data>{gateway.address}</Data>
          {gateway.wan !== undefined && (
            <>
              , internet side <Data>{gateway.wan}</Data>
            </>
          )}
        </>
      )}
      {gateway.address !== undefined && gateway.address6 !== undefined && " · "}
      {gateway.address6 !== undefined && (
        <>
          <Data>{gateway.address6}</Data>
          {gateway.protocols6.length > 0 &&
            `, ${gateway.protocols6.map((each) => pinholeProtocols[each]).join(" and ")}`}
        </>
      )}
    </Fact>
  );
}

export function Addresses({ network }: { network: ReachabilityNodeNetwork }) {
  const translated =
    network.class6 === "nptv6" || network.class6 === "nat66"
      ? translations(network.name)[network.class6]
      : undefined;
  return (
    <Facts look="well">
      {network.interfaces.map((iface) => (
        <Fact key={iface.name} label={iface.tunnel ? `${iface.name} (tunnel)` : iface.name}>
          {iface.addresses.map((address, index) => (
            <Fragment key={address.value}>
              {index > 0 && ", "}
              <Address address={address} />
            </Fragment>
          ))}
        </Fact>
      ))}
      {network.gateway !== null && <Router gateway={network.gateway} />}
      {translated !== undefined && (
        <Fact label={observedLabels["origin.class6"]}>
          <Defined term={translated}>{(word) => word}</Defined>
        </Fact>
      )}
    </Facts>
  );
}

export function Ports({ network }: { network: ReachabilityNodeNetwork }) {
  return (
    <>
      {network.listeners.length > 0 && (
        <Facts look="well">
          {network.listeners.map((listener) => (
            <Fact key={listener.port} label={`Port ${listener.port}`}>
              {listenWords(listener)}
            </Fact>
          ))}
        </Facts>
      )}
      {network.firewall.length > 0 && (
        <Facts look="well">
          {network.firewall.map((rule) => (
            <Fact
              key={`${rule.port}:${rule.family}`}
              label={`Firewall, port ${rule.port} over ${familyNames[rule.family]}`}
            >
              {policies[rule.policy]}
            </Fact>
          ))}
        </Facts>
      )}
      {network.mappings.length > 0 && (
        <Facts look="well">
          {network.mappings.map((mapping) => (
            <MappingFact
              key={`${mapping.family}-${mapping.addr ?? ""}-${mapping.external}`}
              mapping={mapping}
            />
          ))}
        </Facts>
      )}
    </>
  );
}
