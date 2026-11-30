import type { IconSvgElement } from "@hugeicons/react";
import {
  Menu as KitMenu,
  MenuCheckboxItem,
  MenuContent,
  MenuItem as KitMenuItem,
  MenuSeparator,
  MenuTrigger,
} from "@jatassi/kit";
import { Fragment, type ReactElement, type ReactNode } from "react";

import { Icon } from "./icon";
import { useNamed } from "./named";
import type { Tone } from "./sheet";

export type MenuItem =
  | {
      kind?: "action";
      label: string;
      icon?: IconSvgElement | undefined;
      tone?: Tone;
      disabled?: boolean;
      onSelect: () => void;
    }
  | {
      kind: "toggle";
      label: string;
      icon?: IconSvgElement;
      checked: boolean;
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

function Labelled({ icon, label }: { icon: IconSvgElement | undefined; label: string }): ReactNode {
  return (
    <span className="flex items-center gap-2">
      {icon && <Icon icon={icon} className="size-4 shrink-0" />}
      {label}
    </span>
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
                <MenuCheckboxItem
                  key={entry.label}
                  value={entry.label}
                  checked={entry.checked}
                  onCheckedChange={(checked: boolean) => {
                    entry.onCheckedChange(checked);
                  }}
                >
                  <Labelled icon={entry.icon} label={entry.label} />
                </MenuCheckboxItem>
              ) : (
                <KitMenuItem
                  key={entry.label}
                  value={entry.label}
                  label={entry.label}
                  disabled={entry.disabled ?? false}
                  destructive={entry.tone === "danger"}
                  className={entry.tone === "danger" ? "text-bad" : ""}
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
