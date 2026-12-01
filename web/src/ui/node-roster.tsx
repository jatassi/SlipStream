import { NodeRoster as KitNodeRoster, type NodeRowView } from "@jatassi/kit/features";
import type { ReactElement, ReactNode } from "react";

export type { NodeRowView, NodeStanding } from "@jatassi/kit/features";

/** One Node's row: the kit's view, the link it opens, its actions and what sits under its words. */
export type RosterEntry = {
  readonly view: NodeRowView;
  /** The link to the Node, which renders the row's words. */
  readonly link: ReactElement;
  readonly actions: ReactNode;
  readonly detail: ReactNode;
};

/**
 * Every Node on the kit's Node roster: a tray with the count, one row per
 * Node with its lamp, name, state, activity and Role chips, each row's words
 * inside its link, and a footer band such as an offer to add the next one.
 */
export function NodeRoster({
  title,
  label,
  roles,
  entries,
  footer,
}: {
  readonly title: string;
  readonly label: string;
  /** The accessible name of a row's Role chips. */
  readonly roles: string;
  readonly entries: readonly RosterEntry[];
  readonly footer?: ReactNode;
}) {
  const byId = new Map(entries.map((entry) => [entry.view.id, entry]));
  const entryOf = ({ id }: NodeRowView): RosterEntry => {
    const entry = byId.get(id);
    if (entry === undefined) {
      throw new Error(`the roster has no row ${id}`);
    }
    return entry;
  };
  return (
    <KitNodeRoster
      copy={{ title, list: label, roles }}
      nodes={entries.map(({ view }) => view)}
      link={(node) => entryOf(node).link}
      actions={(node) => entryOf(node).actions}
      detail={(node) => entryOf(node).detail}
      footer={footer}
    />
  );
}
