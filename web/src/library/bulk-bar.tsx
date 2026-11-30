import { useState } from "react";

import { countWords } from "../format";
import { BulkBar as Bar } from "../ui/bulk-bar";
import { useBulkActions, useBulkSearch } from "./bulk-actions";
import { BulkDialog, type BulkDialogKind } from "./bulk-dialogs";
import type { Picking } from "./picking";

const anyWork = { one: "Work", many: "Works" } as const;

function typeOf(picked: Picking["picked"]) {
  const [first] = picked;
  return first !== undefined && picked.every((work) => work.type.id === first.type.id)
    ? first.type
    : undefined;
}

/**
 * What the picked Works can do together, each one request that answers per
 * Work. An action acts on every pick, the ones the filters hide included,
 * as the bar says.
 */
export function BulkBar({ picking }: { picking: Picking }) {
  const [dialog, setDialog] = useState<BulkDialogKind>();
  const { picked, hidden } = picking;
  const search = useBulkSearch(picked);
  const actions = useBulkActions(picked, setDialog, search.action);
  const type = typeOf(picked);
  const oneType = type !== undefined;
  return (
    <Bar
      of="Works"
      summary={
        <>
          {picked.length === 0
            ? "Select Works to change them together."
            : `${countWords(picked.length, type ? { one: type.work.one.toLowerCase(), many: type.work.many.toLowerCase() } : anyWork)} selected`}
          {hidden > 0 && <span className="text-muted">{` · ${hidden} hidden by filters`}</span>}
        </>
      }
      actions={
        picked.length === 0
          ? []
          : actions.map((action) =>
              Object.assign({}, action, { unavailable: action.oneTypeOnly && !oneType }),
            )
      }
      note={
        !oneType && (
          <span className="text-small text-muted">
            Select Works of one kind of media to change their Profile or library root.
          </span>
        )
      }
      onSelectAll={picking.toggleAll}
      onDone={picking.done}
    >
      {search.dialog}
      <BulkDialog
        kind={dialog}
        type={type}
        picked={picked}
        onClose={() => {
          setDialog(undefined);
        }}
      />
    </Bar>
  );
}
