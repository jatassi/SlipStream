import { Link } from "@tanstack/react-router";
import { useState } from "react";

import { sentenceOf } from "../api/errors";
import type {
  NodesNode,
  RelayingForward,
  RelayingListener,
  RelayingMove,
  RelayingMoveWaitingOnItem,
  RelayingTraffic,
} from "../api/gen/model";
import { useListNodesSuspense, writeOff } from "../api/gen/query/nodes/nodes";
import { useGetNodeRelaySuspense } from "../api/gen/query/relaying/relaying";
import { bytes } from "../format";
import { blocks, refusedOutcome } from "../nodes/roles";
import { familyNames } from "../remote-access/words";
import { sectionOf } from "../shell/node-sections";
// oxlint-disable-next-line import/max-dependencies -- the section reads the relay and the Nodes, draws its move, forwards, traffic and listeners, and stops the old relay
import { Button } from "../ui/button";
import { Callout } from "../ui/callout";
import { ConfirmDialog } from "../ui/confirm-dialog";
import { Data } from "../ui/data";
import { Details } from "../ui/details";
import { Empty } from "../ui/empty";
import { Fact, Facts } from "../ui/facts";
import { type Column, Table } from "../ui/table";
import { Tray } from "../ui/tray";
import { useSetUpRelay } from "./setup/use-set-up-relay";

/** How often the section reads the relay's figures again, as often as the relay reports them. */
const figuresEvery = 10_000;

type Names = (nodeId: string) => string;

const rate = (perSecond: number) => `${bytes(perSecond)}/s`;

const portWords = (transport: string, port: number) => `${transport.toUpperCase()} ${port}`;

function columnsOf(names: Names): readonly [Column<RelayingForward>, ...Column<RelayingForward>[]] {
  return [
    { id: "route", header: "Route", cell: (forward) => forward.label },
    {
      id: "port",
      header: "Public port",
      cell: (forward) => <Data>{portWords(forward.transport, forward.publicPort)}</Data>,
    },
    { id: "target", header: "Goes to", cell: (forward) => names(forward.target) },
    { id: "open", header: "Connections", align: "end", cell: (forward) => forward.open },
    { id: "in", header: "From players", align: "end", cell: (forward) => rate(forward.inBps) },
    { id: "out", header: "To players", align: "end", cell: (forward) => rate(forward.outBps) },
  ];
}

function Forwards({
  node,
  forwards,
  names,
}: {
  node: NodesNode;
  forwards: readonly RelayingForward[];
  names: Names;
}) {
  return (
    <Tray title="Routes" count={forwards.length}>
      {forwards.length === 0 ? (
        <Empty
          look="sheet"
          action={
            <Button nativeButton={false} render={<Link to="/nodes/remote-access" />}>
              Open Remote access
            </Button>
          }
        >
          Nothing goes through {node.name} yet. Turn on Through the Relay Node for a route in Remote
          access.
        </Empty>
      ) : (
        <Table
          label={`Routes through ${node.name}`}
          columns={columnsOf(names)}
          rows={forwards}
          rowKey={(forward) => forward.exposure}
          stackBelow={640}
        />
      )}
    </Tray>
  );
}

const trafficWords = (traffic: RelayingTraffic) =>
  `${bytes(traffic.in)} from players · ${bytes(traffic.out)} to players`;

function Listeners({ listeners }: { listeners: readonly RelayingListener[] }) {
  return (
    <Details>
      <div className="mt-2">
        <Facts look="well">
          {listeners.map((listener) => (
            <Fact
              key={`${listener.transport}:${listener.publicPort}:${listener.family}`}
              label={`${portWords(listener.transport, listener.publicPort)} over ${familyNames[listener.family]}`}
            >
              {listener.bound ? "Listening" : (listener.problem ?? "Not listening")}
            </Fact>
          ))}
        </Facts>
      </div>
    </Details>
  );
}

const waits: { readonly [W in RelayingMoveWaitingOnItem]: (to: string) => string } = {
  dns: (to) => `the DNS records point only to ${to}`,
  plex: (to) => `plex.tv lists ${to}'s address for Plex`,
};

function moveWords(move: RelayingMove, names: Names): { subject: string; sentence: string } {
  const from = names(move.from);
  if (move.to === undefined) {
    return {
      subject: "No Node has the Relaying Role",
      sentence: `${from} keeps forwarding until you stop it.`,
    };
  }
  const to = names(move.to);
  const until = move.waitingOn.map((wait) => waits[wait](to));
  return {
    subject: `Moving the relay to ${to}`,
    sentence:
      until.length === 0
        ? `${from} stops forwarding once the move finishes.`
        : `${from} keeps forwarding until ${until.join(" and ")}.`,
  };
}

async function stopForwarding(nodeId: string): Promise<void> {
  try {
    await writeOff(nodeId, { roles: ["relaying"] });
  } catch (error) {
    const outcome = refusedOutcome(error);
    throw new Error(outcome === undefined ? sentenceOf(error) : blocks(outcome).join(" "), {
      cause: error,
    });
  }
}

function Move({
  move,
  names,
  onStopped,
}: {
  move: RelayingMove;
  names: Names;
  onStopped: () => Promise<unknown>;
}) {
  const [stopping, setStopping] = useState(false);
  const from = names(move.from);
  const { subject, sentence } = moveWords(move, names);
  return (
    <>
      <Callout
        tone="warn"
        chip="Moving"
        subject={subject}
        since={move.since}
        action={{
          label: "Stop the old relay",
          onClick: () => {
            setStopping(true);
          },
        }}
      >
        {sentence}
      </Callout>
      <ConfirmDialog
        title={`Stop forwarding on ${from}?`}
        confirmLabel={`Stop forwarding on ${from}`}
        look="fail"
        open={stopping}
        onOpenChange={setStopping}
        onConfirm={async () => {
          await stopForwarding(move.from);
          await onStopped();
        }}
      >
        <p>
          {`${from} stops accepting new connections now and closes the open ones shortly after. Players whose DNS cache or Plex app still has ${from}'s address can't connect until it updates.`}
        </p>
      </ConfirmDialog>
    </>
  );
}

const relaySection = sectionOf("relay");

/**
 * A Relay Node's section: the move it is part of, what it forwards with the
 * traffic now, its traffic this UTC month and over the last 30 days, and its
 * public listeners per family under Details, and Replace relay.
 */
export function RelaySection({ node }: { node: NodesNode }) {
  const { nodes } = useListNodesSuspense().data;
  const relaying = relaySection.shows?.(node, nodes) !== false;
  const relay = useGetNodeRelaySuspense(node.id, {
    query: { refetchInterval: relaying ? figuresEvery : false },
  });
  const names: Names = (nodeId) => nodes.find((each) => each.id === nodeId)?.name ?? nodeId;
  const { forwards, month, last30, listeners, move } = relay.data;
  const setUp = useSetUpRelay();
  if (!relaying) {
    return <p className="text-muted">{`${node.name} isn't a Relay Node now.`}</p>;
  }
  return (
    <div className="flex max-w-[880px] flex-col gap-5">
      {move !== undefined && <Move move={move} names={names} onStopped={() => relay.refetch()} />}
      <Forwards node={node} forwards={forwards} names={names} />
      <Facts look="well">
        <Fact label="This month (UTC)">{trafficWords(month)}</Fact>
        <Fact label="Last 30 days">{trafficWords(last30)}</Fact>
      </Facts>
      <Listeners listeners={listeners} />
      <div>
        <Button
          onClick={() => {
            setUp.start("replace");
          }}
        >
          Replace relay
        </Button>
      </div>
      {setUp.dialog}
    </div>
  );
}
