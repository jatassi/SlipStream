import { MoreHorizontalIcon } from "@hugeicons/core-free-icons";
import type { IconSvgElement } from "@hugeicons/react";
import type { ReactNode } from "react";

import { Button } from "./button";
import { IconButton } from "./icon-button";
import { Menu, type MenuEntry } from "./menu";
import { useShell } from "./shell-context";

export type BulkBarAction = {
  readonly label: string;
  readonly icon: IconSvgElement | undefined;
  readonly busy: boolean;
  readonly danger: boolean;
  /** A desktop bar keeps it in its More actions menu, so the bar stays one row. */
  readonly secondary: boolean;
  /** The picks can't take it: a desktop bar leaves its button out, and a menu shows it disabled. */
  readonly unavailable: boolean;
  readonly onSelect: () => void;
};

// It floats at the bottom of the view, above a phone's tabs, and comes after
// the rows so that opening it never moves them.
const floating =
  "sticky z-10 mt-4 flex items-center gap-2 rounded-card bg-popover py-2 pl-4 shadow-float ring-1 ring-hairline ring-inset backdrop-blur-[30px] backdrop-saturate-[1.7]";

const placed = {
  phone: "bottom-[calc(env(safe-area-inset-bottom)+57px)] pr-2",
  desktop: "bottom-3 flex-wrap pr-4",
} as const;

function BulkMenu({
  name,
  lead,
  actions,
}: {
  name: string;
  lead: readonly MenuEntry[];
  actions: readonly BulkBarAction[];
}) {
  const items: MenuEntry[] = [
    ...lead,
    ...(lead.length > 0 && actions.length > 0 ? ["separator" as const] : []),
    ...actions.map(({ label, icon, busy, danger, unavailable, onSelect }): MenuEntry => ({
      label,
      icon,
      tone: danger ? "danger" : "default",
      disabled: busy || unavailable,
      onSelect,
    })),
  ];
  return (
    <Menu
      label={name}
      trigger={<IconButton icon={MoreHorizontalIcon} label={name} />}
      items={items}
    />
  );
}

function BulkButtons({
  actions,
  note,
  onSelectAll,
}: {
  actions: readonly BulkBarAction[];
  note: ReactNode;
  onSelectAll: () => void;
}) {
  const secondary = actions.filter((action) => action.secondary);
  return (
    <>
      <Button look="ghost" onClick={onSelectAll}>
        Select all
      </Button>
      {actions
        .filter((action) => !action.secondary && !action.unavailable)
        .map(({ label, icon, busy, danger, onSelect }) => (
          <Button
            key={label}
            icon={icon}
            busy={busy}
            look={danger ? "ghost" : "default"}
            onClick={onSelect}
          >
            {label}
          </Button>
        ))}
      {secondary.length > 0 && <BulkMenu name="More actions" lead={[]} actions={secondary} />}
      {actions.length > 0 && note}
    </>
  );
}

/**
 * The floating bar over picked rows, such as the Library's Works or the
 * Requests queue. On a phone Select all and the actions sit in one menu,
 * and on a desktop the secondary actions do, so the bar stays one row.
 */
export function BulkBar({
  of,
  summary,
  actions,
  note,
  onSelectAll,
  onDone,
  children,
}: {
  /** What the rows are, in the plural, which names the bar and its menu: "Works". */
  of: string;
  /** What is picked, such as "3 films selected". */
  summary: ReactNode;
  /** What the picks can do together; none while nothing is picked. */
  actions: readonly BulkBarAction[];
  /** A line after a desktop bar's actions, such as why some are left out. */
  note?: ReactNode;
  onSelectAll: () => void;
  onDone: () => void;
  /** The dialogs the actions open. */
  children?: ReactNode;
}) {
  const phone = useShell() === "phone";
  return (
    <div
      role="toolbar"
      aria-label={`Selected ${of}`}
      className={`${floating} ${placed[phone ? "phone" : "desktop"]}`}
    >
      <span className="mr-auto min-w-0 text-ink-1 tabular-nums">{summary}</span>
      {phone ? (
        <BulkMenu
          name={`Actions for the selected ${of}`}
          lead={[{ label: "Select all", onSelect: onSelectAll }]}
          actions={actions}
        />
      ) : (
        <BulkButtons actions={actions} note={note} onSelectAll={onSelectAll} />
      )}
      <Button look="ghost" onClick={onDone}>
        Done
      </Button>
      {children}
    </div>
  );
}
