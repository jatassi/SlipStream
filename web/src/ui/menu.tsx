import {
  Menu as KitMenu,
  MenuCheckboxItem,
  MenuContent,
  MenuItem as KitMenuItem,
  MenuSeparator,
  MenuTrigger,
} from "@jatassi/kit";
import { Fragment, type ReactElement, type ReactNode } from "react";

import { Icon, type IconName } from "./icon";
import { useNamed } from "./named";
import type { Tone } from "./sheet";

export type MenuItem =
  | {
      kind?: "action";
      label: string;
      icon?: IconName | undefined;
      tone?: Tone;
      disabled?: boolean;
      onSelect: () => void;
    }
  | {
      kind: "toggle";
      label: string;
      icon?: IconName;
      checked: boolean;
      disabled?: boolean;
      /** A second line under the label, such as why it is disabled. */
      description?: string | undefined;
      onCheckedChange: (checked: boolean) => void;
    };

export type MenuEntry = MenuItem | "separator";

export type MenuProps = {
  trigger: ReactElement;
  label: string;
  items: readonly MenuEntry[];
};

function groupsOf(items: readonly MenuEntry[]): MenuItem[][] {
  const groups: MenuItem[][] = [[]];
  for (const entry of items) {
    if (entry === "separator") {
      groups.push([]);
    } else {
      groups.at(-1)?.push(entry);
    }
  }
  return groups.filter((group) => group.length > 0);
}

const keyOf = (group: readonly MenuItem[]) => group.map((item) => item.label).join("\n");

function Labelled({ icon, label }: { icon: IconName | undefined; label: string }): ReactNode {
  return (
    <span className="flex items-center gap-2">
      {icon && <Icon icon={icon} className="shrink-0" />}
      {label}
    </span>
  );
}

function ToggleItem({ toggle }: { toggle: Extract<MenuItem, { kind: "toggle" }> }) {
  return (
    <MenuCheckboxItem
      value={toggle.label}
      checked={toggle.checked}
      disabled={toggle.disabled ?? false}
      description={toggle.description}
      onCheckedChange={(checked: boolean) => {
        toggle.onCheckedChange(checked);
      }}
    >
      <Labelled icon={toggle.icon} label={toggle.label} />
    </MenuCheckboxItem>
  );
}

/** The kit's menu: a popover on desktop and a bottom sheet on a small touch screen. */
export function Menu({ trigger, label, items }: MenuProps) {
  const groups = groupsOf(items);
  const { naming, name } = useNamed(label);
  const actions = new Map(
    groups.flat().flatMap((item) => (item.kind === "toggle" ? [] : [[item.label, item.onSelect]])),
  );
  return (
    <KitMenu
      presentation="auto"
      onAction={(value: string) => {
        actions.get(value)?.();
      }}
    >
      <MenuTrigger render={trigger} />
      {name}
      <MenuContent align="start" {...naming} className="min-w-[220px]">
        {groups.map((group, index) => (
          <Fragment key={keyOf(group)}>
            {index > 0 && <MenuSeparator />}
            {group.map((entry) =>
              entry.kind === "toggle" ? (
                <ToggleItem key={entry.label} toggle={entry} />
              ) : (
                <KitMenuItem
                  key={entry.label}
                  value={entry.label}
                  label={entry.label}
                  disabled={entry.disabled ?? false}
                  destructive={entry.tone === "danger"}
                >
                  <Labelled icon={entry.icon} label={entry.label} />
                </KitMenuItem>
              ),
            )}
          </Fragment>
        ))}
      </MenuContent>
    </KitMenu>
  );
}
