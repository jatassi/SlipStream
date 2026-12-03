import { rowWords } from "../../../../handover/words";
import { IconButton } from "../../../../ui/icon-button";
import { Menu, type MenuEntry } from "../../../../ui/menu";
import type { Acting } from "../-manage/dialogs";
import type { NodeRow } from "./view";

function itemsOf(node: NodeRow, act: (acting: Acting) => void): MenuEntry[] {
  const on = (kind: Acting["kind"]) => () => {
    act({ kind, nodeId: node.id });
  };
  return [
    { label: "Rename", icon: "pencil", onSelect: on("rename") },
    ...(!node.controller && node.state === "online"
      ? [
          {
            label: rowWords.worker.action,
            icon: "swap",
            onSelect: on("handover"),
          } satisfies MenuEntry,
        ]
      : []),
    ...(node.holds
      ? [{ label: "Write off", icon: "blocked", onSelect: on("write-off") } satisfies MenuEntry]
      : []),
    "separator",
    { label: "Remove", icon: "trash", tone: "danger", onSelect: on("remove") },
  ];
}

/** Rename, Make this the Controller for a connected Worker, Write off when the Node holds work, and Remove. */
export function RowMenu({ node, act }: { node: NodeRow; act: (acting: Acting) => void }) {
  return (
    <Menu
      label={`${node.name} actions`}
      trigger={<IconButton icon="more" label={`${node.name} actions`} />}
      items={itemsOf(node, act)}
    />
  );
}
