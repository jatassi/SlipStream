import type { ReactNode } from "react";

import type {
  MediaserversChangeView as Change,
  MediaserversChangeViewKind as Kind,
} from "../../api/gen/model";
import { Chip } from "../../ui/chip";
import { Data } from "../../ui/data";
import { ListRow } from "../../ui/list";
import { PlainTime } from "../../ui/relative-time";
import { SignalChip } from "../../ui/signal-chip";
import { fileName } from "./paths";

/** Where a change stands, as the Admin reads it. A due change whose last attempt failed is failing. */
export type Standing = "waiting" | "sending" | "failing" | "sent" | "lost";

export function standingOf(change: Change): Standing {
  if (change.state === "sent") {
    return change.lost.length > 0 ? "lost" : "sent";
  }
  if (change.state === "sending") {
    return "sending";
  }
  return change.state === "due" && change.problem !== undefined ? "failing" : "waiting";
}

const chips: { readonly [S in Standing]: ReactNode } = {
  waiting: <Chip>Waiting</Chip>,
  sending: <Chip>Sending</Chip>,
  failing: <SignalChip kind="fail">Failing</SignalChip>,
  sent: <Chip>Sent</Chip>,
  lost: <SignalChip kind="warn">Lost data</SignalChip>,
};

const kindLabels: { readonly [K in Kind]: string } = {
  added: "New file",
  replaced: "Replaced file",
  removed: "Removed file",
  moved: "Rename",
  sidecar_added: "New subtitle file",
  sidecar_replaced: "Replaced subtitle file",
  sidecar_removed: "Removed subtitle file",
  library: "Refresh",
};

function ChangeDetail({ change }: { change: Change }) {
  return (
    <div className="flex flex-col gap-0.5 pt-1 pb-1 text-small text-muted">
      <p className="text-pretty">{change.words}</p>
      {change.path !== "" && (
        <Data className="text-muted [overflow-wrap:anywhere]">{change.path}</Data>
      )}
      {change.fromPath !== undefined && (
        <span className="text-muted">
          {"From "}
          <Data className="[overflow-wrap:anywhere]">{change.fromPath}</Data>
        </span>
      )}
    </div>
  );
}

/** One change: its file, what kind it is and when, where it stands, and what it did or waits for. */
export function ChangeRow({ change }: { change: Change }) {
  return (
    <ListRow
      title={change.kind === "library" ? "Whole library" : fileName(change.path)}
      meta={
        <>
          {kindLabels[change.kind]} ·{" "}
          <PlainTime at={change.sentAt ?? change.createdAt} form="age" />
        </>
      }
      trailing={chips[standingOf(change)]}
      detail={<ChangeDetail change={change} />}
    />
  );
}
