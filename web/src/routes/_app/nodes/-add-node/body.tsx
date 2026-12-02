import { PairingCard, type PairingCopy, type PairingOpenCodes } from "../../../../ui/pairing";
import { SignalLine } from "../../../../ui/signal-line";
import { KeyCheck } from "./key-check";
import { AddressContent, NodeAddress, addressAsk } from "./node-address";
import { OpenCodes } from "./open-codes";
import type { AddNodeState } from "./state";
import { Waiting } from "./waiting";
import { type Mint, MintButton, Unshown, waysOf } from "./ways";

/** The dialog shows the code's waiting stage alone, so only the code's words are read. */
const pairingCopy: PairingCopy = {
  title: "Add a Node",
  idle: {
    lead: (host) => `Make a Join Code, then use it on the new Node to pair it with ${host}.`,
    start: "New Join Code",
  },
  code: { label: "Join Code", copy: "Copy Join Code", copied: "Copied Join Code" },
  facts: { key: "Key", link: "Connection", took: "Took" },
  choose: {
    paired: (node) => `${node} paired.`,
    groups: "Roles",
    summary: (node, roles) =>
      roles.length === 0 ? `Pick the Roles ${node} runs.` : `${node} runs ${roles.join(", ")}.`,
    add: (node) => `Add ${node}`,
  },
};

function Closed({ text, mint }: { text: string; mint: Mint }) {
  return (
    <div className="flex flex-wrap items-center gap-3">
      <p className="flex-1 text-muted">{text}</p>
      <MintButton {...mint} />
    </div>
  );
}

export type BodyProps = {
  readonly id: string;
  readonly state: AddNodeState;
  readonly controller: string;
  readonly mint: Mint;
  readonly open: PairingOpenCodes;
};

function Stage({ id, state, controller, mint }: Omit<BodyProps, "open">) {
  switch (state.kind) {
    case "loading": {
      return <Waiting text="Loading the Join Code…" />;
    }
    case "failed": {
      return (
        <SignalLine tone="fail" announce>
          {state.sentence}
        </SignalLine>
      );
    }
    case "expired": {
      return <Closed text="This Join Code expired before a Node used it." mint={mint} />;
    }
    case "revoked": {
      return <Closed text="This Join Code was revoked, so no Node can use it." mint={mint} />;
    }
    case "pairing": {
      return <Waiting text="A Node used the code. Waiting for it to connect…" />;
    }
    case "paired": {
      return <KeyCheck node={state.node} reached={state.reached} />;
    }
    case "open": {
      return (
        <div className="flex flex-col gap-5">
          <Unshown left={state.left} mint={mint} />
          <Waiting text="Waiting for the new Node to pair…" />
          <NodeAddress id={id} controller={controller} dial={state.dial} />
        </div>
      );
    }
    default: {
      return state satisfies never;
    }
  }
}

/**
 * Where the code the dialog follows stands. A code whose text this page made
 * is the kit's pairing card, with its open codes and the Node address form;
 * every other stage draws its own line over the open codes.
 */
export function Body({ id, state, controller, mint, open }: BodyProps) {
  if (state.kind === "open" && state.code !== undefined) {
    const { code, left, dial } = state;
    return (
      <PairingCard
        variant="plain"
        copy={pairingCopy}
        view={{
          stage: "waiting",
          code,
          expires:
            left === undefined
              ? "Each code works for one Node."
              : `Expires in ${left}. Each code works for one Node.`,
          line: "Waiting for the new Node to pair…",
          ways: waysOf(code),
        }}
        openCodes={open}
        address={{
          ask: addressAsk(controller),
          open: dial.kind !== "none",
          content: <AddressContent id={id} controller={controller} dial={dial} />,
        }}
      />
    );
  }
  return (
    <div className="flex flex-col gap-6">
      <Stage id={id} state={state} controller={controller} mint={mint} />
      {state.kind !== "paired" && <OpenCodes open={open} />}
    </div>
  );
}
