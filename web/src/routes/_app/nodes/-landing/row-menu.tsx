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
    ...(node.holds
      ? [{ label: "Write off", icon: "blocked", onSelect: on("write-off") } satisfies MenuEntry]
      : []),
    "separator",
    { label: "Remove", icon: "trash", tone: "danger", onSelect: on("remove") },
  ];
}

/** Rename, Write off when the Node holds work, and Remove. */
export function RowMenu({ node, act }: { node: NodeRow; act: (acting: Acting) => void }) {
  return (
    <Menu
      label={`${node.name} actions`}
      trigger={<IconButton icon="more" label={`${node.name} actions`} />}
      items={itemsOf(node, act)}
    />
  );
}
