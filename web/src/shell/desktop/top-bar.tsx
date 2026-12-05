import { type ComponentType, createContext, use } from "react";

import { adminFeed } from "../../notifications/admin-feed";
import { Bell } from "../../notifications/bell";
import { TasksCapsule } from "../../tasks/capsule";
import { Kbd } from "../../ui/kbd";
import { TopBar as Bar, TopBarSearch } from "../../ui/shell";
import { ConnectionLine } from "../connection-line";
import { openPalette, paletteShortcut } from "../palette-state";
import { Brand } from "./brand";
import { TopBarRates } from "./top-bar-rates";

export const ActionSlotTarget = createContext<(element: HTMLElement | null) => void>(() => {});

function PageAction() {
  return <div ref={use(ActionSlotTarget)} className="contents" />;
}

function AdminBell() {
  return <Bell feed={adminFeed} />;
}

type TopBarSlot = { readonly id: string; readonly Slot: ComponentType };

// The right side's order is fixed: the connection line first, the page's
// main action last, and each later spec's control as a row between them.
const topBarSlots = [
  { id: "connection", Slot: ConnectionLine },
  { id: "tasks", Slot: TasksCapsule },
  { id: "rates", Slot: TopBarRates },
  { id: "bell", Slot: AdminBell },
  { id: "page-action", Slot: PageAction },
] as const satisfies readonly TopBarSlot[];

export function TopBar() {
  return (
    <Bar
      brand={<Brand />}
      search={
        <TopBarSearch
          label="Search Works or run a command"
          shortcut={<Kbd shortcut={paletteShortcut} />}
          aria-keyshortcuts={paletteShortcut.keys}
          onClick={openPalette}
        />
      }
    >
      {topBarSlots.map(({ id, Slot }) => (
        <Slot key={id} />
      ))}
    </Bar>
  );
}
