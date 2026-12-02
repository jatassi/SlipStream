import {
  PairingCard,
  type PairingCopy,
  type PairingOpenCodes,
  type PairingView,
} from "../../../../ui/pairing";
import { SignalLine } from "../../../../ui/signal-line";
import { AddressContent, NodeAddress, addressAsk } from "./node-address";
import { OpenCodes } from "./open-codes";
import type { AddNodeState } from "./state";
import { Waiting } from "./waiting";
import { waysOf } from "./ways";

/** Makes a new Join Code; the kit shows its button pending until it settles. */
export type Mint = () => Promise<void>;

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

export type BodyProps = {
  readonly id: string;
  readonly state: AddNodeState;
  readonly controller: string;
  readonly mint: Mint;
  readonly open: PairingOpenCodes;
};

const renew = "New Join Code";

const waitingOf = (code: string, left: string | undefined): PairingView => ({
  stage: "waiting",
  code,
  expires:
    left === undefined
      ? "Each code works for one Node."
      : `Expires in ${left}. Each code works for one Node.`,
  line: "Waiting for the new Node to pair…",
  ways: waysOf(code),
});

/** The kit's stage for every stage it draws whole, so the dialog shows the kit's card with its open codes. */
function viewOf(state: AddNodeState): PairingView | undefined {
  switch (state.kind) {
    case "loading": {
      return { stage: "loading", line: "Loading the Join Code…" };
    }
    case "expired": {
      return { stage: "expired", line: "This Join Code expired before a Node used it.", renew };
    }
    case "revoked": {
      return {
        stage: "revoked",
        line: "This Join Code was revoked, so no Node can use it.",
        renew,
      };
    }
    case "pairing": {
      return { stage: "loading", line: "A Node used the code. Waiting for it to connect…" };
    }
    case "paired": {
      const { node, reached } = state;
      return {
        stage: "paired",
        node: node.name,
        line: `${node.name} paired.`,
        key: node.key,
        link: reached,
      };
    }
    case "open": {
      return state.code === undefined ? undefined : waitingOf(state.code, state.left);
    }
    case "failed": {
      return undefined;
    }
    default: {
      return state satisfies never;
    }
  }
}

/** A code made before the page reloaded, whose text the Controller never kept. */
const unshownLine = (left: string | undefined) =>
  `SlipStream shows a Join Code only once, when you make it.${
    left === undefined ? "" : ` This one still works for ${left}.`
  } If you don't have it, make a new one.`;

/** A code whose text a reload lost: the kit's line to make a new one, then the waiting line and address form. */
function Unshown({
  id,
  state,
  controller,
  mint,
}: {
  id: string;
  state: AddNodeState;
  controller: string;
  mint: Mint;
}) {
  return (
    <div className="flex flex-col gap-5">
      <PairingCard
        variant="plain"
        copy={pairingCopy}
        view={{
          stage: "unshown",
          line: unshownLine(state.kind === "open" ? state.left : undefined),
          renew,
        }}
        onStart={mint}
      />
      <Waiting text="Waiting for the new Node to pair…" />
      {state.kind === "open" && <NodeAddress id={id} controller={controller} dial={state.dial} />}
    </div>
  );
}

/**
 * Where the code the dialog follows stands, on the kit's pairing card with
 * its open codes and the Node address form. A failed read is a line over the
 * open codes, and a code whose text a reload lost keeps its waiting line and
 * address form between the card and the open codes.
 */
export function Body({ id, state, controller, mint, open }: BodyProps) {
  const view = viewOf(state);
  if (view !== undefined) {
    return (
      <div className="flex flex-col gap-3">
        <PairingCard
          variant="plain"
          copy={pairingCopy}
          view={view}
          onStart={mint}
          openCodes={open}
          address={
            state.kind === "open"
              ? {
                  ask: addressAsk(controller),
                  open: state.dial.kind !== "none",
                  content: <AddressContent id={id} controller={controller} dial={state.dial} />,
                }
              : undefined
          }
        />
        {state.kind === "paired" && (
          <p className="text-muted">
            Check that the key matches the one {state.node.name} shows, so you know you paired the
            right machine.
          </p>
        )}
      </div>
    );
  }
  return (
    <div className="flex flex-col gap-6">
      {state.kind === "failed" ? (
        <SignalLine tone="fail" announce>
          {state.sentence}
        </SignalLine>
      ) : (
        <Unshown id={id} state={state} controller={controller} mint={mint} />
      )}
      <OpenCodes open={open} />
    </div>
  );
}
