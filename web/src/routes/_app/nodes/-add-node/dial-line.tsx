import { useQuery } from "@tanstack/react-query";

import { getGetSystemQueryKey, getSystem } from "../../../../api/gen/query/system/system";
import { SignalLine } from "../../../../ui/signal-line";
import { portOf } from "../-node";
import type { Dial } from "./state";
import { Waiting } from "./waiting";

const where = (addresses: readonly string[]) => addresses.join(" or ");

/** Neither end can reach the other, so the line names the Controller's connection port to open. */
function CantConnect({ controller }: { controller: string }) {
  const system = useQuery({
    queryKey: getGetSystemQueryKey(),
    queryFn: ({ signal }) => getSystem({ signal }),
  }).data;
  if (system === undefined) {
    return null;
  }
  return (
    <SignalLine tone="warn" announce>
      {`${controller} and the new Node can't connect to each other, so the new Node can't be added yet. Open port ${portOf(system.listeners.link)} on one of them.`}
    </SignalLine>
  );
}

/** How the Controller's dial to a pasted Node address is going. */
export function DialLine({ dial, controller }: { dial: Dial; controller: string }) {
  if (dial.kind === "none") {
    return null;
  }
  if (dial.kind === "dialing") {
    return (
      <Waiting text={`${controller} is connecting to the new Node at ${where(dial.addresses)}…`} />
    );
  }
  return <CantConnect controller={controller} />;
}
