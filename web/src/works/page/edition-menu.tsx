import type { ReactNode } from "react";

import type { TargetsEditions } from "../../api/gen/model";
import { IconButton } from "../../ui/icon-button";
import { Menu, type MenuEntry } from "../../ui/menu";
import { editionsChange } from "./editions";
import type { MatrixRow, MatrixShown } from "./matrix-model";

// The Work's own list after the Admin stops wanting one cut or moves it.
function editionEntries(row: MatrixRow, shown: MatrixShown): MenuEntry[] {
  const { editions } = shown.wants;
  if (editions.kind === "any") {
    return [];
  }
  const { cuts } = editions;
  const at = cuts.indexOf(row.edition);
  const saving = (next: string[]) => () => {
    const list: TargetsEditions = { kind: "cuts", cuts: next };
    void shown.save(editionsChange({ work: shown.work, editions: list }));
  };
  const moved = (to: number) => {
    const next = cuts.filter((key) => key !== row.edition);
    next.splice(to, 0, row.edition);
    return next;
  };
  return [
    ...(at > 0 ? [{ label: "Move up", onSelect: saving(moved(at - 1)) }] : []),
    ...(at < cuts.length - 1 ? [{ label: "Move down", onSelect: saving(moved(at + 1)) }] : []),
    ...(cuts.length > 1
      ? [
          {
            label: `Remove ${row.name}`,
            tone: "danger" as const,
            onSelect: saving(cuts.filter((key) => key !== row.edition)),
          },
        ]
      : []),
  ];
}

/** Moving or dropping the Edition in the Work's own list. */
export function EditionMenu({ row, shown }: { row: MatrixRow; shown: MatrixShown }): ReactNode {
  const entries = editionEntries(row, shown);
  return entries.length === 0 ? null : (
    <Menu
      label={`Actions for ${row.name}`}
      trigger={<IconButton icon="more" label={`Actions for ${row.name}`} />}
      items={entries}
    />
  );
}
