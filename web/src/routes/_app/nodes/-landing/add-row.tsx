import { Icon } from "../../../../ui/icon";
import type { Adding } from "../-add-node/add-node";
import { rowKeys } from "./rows";

/** With one machine, the Roster offers the next one in its own row. */
export function AddRow({ adding }: { adding: Adding }) {
  return (
    <button
      type="button"
      {...rowKeys}
      onClick={adding.start}
      data-hover="fill"
      className="-mx-2 flex w-[calc(100%+1rem)] items-center gap-3 rounded-field px-2 py-1 text-left"
    >
      <Icon icon="plus" className="shrink-0 text-muted" />
      <span className="flex min-w-0 flex-1 flex-col gap-0.5">
        <span className="text-body text-text">Add a Node</span>
        <span className="text-small text-muted">
          Pair another machine to search, download or serve from it.
        </span>
      </span>
    </button>
  );
}

/** With one machine, the Diagram offers the next one beside its tile, in the Roster row's words. */
export function AddOnDiagram({ adding }: { adding: Adding }) {
  return (
    <button
      type="button"
      onClick={adding.start}
      data-role="float"
      data-hover="fill"
      className="absolute right-4 bottom-4 flex max-w-72 items-center gap-3 rounded-menu px-4 py-3 text-left"
    >
      <Icon icon="plus" className="shrink-0 text-muted" />
      <span className="flex min-w-0 flex-1 flex-col gap-0.5">
        <span className="text-body text-text">Add a Node</span>
        <span className="text-small text-muted">
          Pair another machine to search, download or serve from it.
        </span>
      </span>
    </button>
  );
}
