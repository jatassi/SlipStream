import { imageArtwork } from "@jatassi/kit";
import {
  CommandPalette as KitPalette,
  type PaletteCopy,
  type PaletteGroup as KitGroup,
} from "@jatassi/kit/features";
import { type ReactNode, useEffect, useRef } from "react";

import { sized } from "./artwork";

export type PaletteOption = {
  readonly id: string;
  readonly label: string;
  readonly meta?: string | undefined;
  /** A poster route that leads the option, such as a Work's; null for a Work with none. */
  readonly poster?: string | null | undefined;
  readonly choose: () => void;
};

export type PaletteGroup = { readonly label: string; readonly items: PaletteOption[] };

/**
 * The kit's command palette over results SlipStream finds for the query, a
 * float on desktop and a sheet on a phone. The highlight stays on its result
 * while the results change under it, and moves to the top result when its
 * result leaves.
 */
export function CommandPalette({
  label,
  open,
  onOpenChange,
  query,
  onQueryChange,
  groups,
  empty,
}: {
  label: string;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  query: string;
  onQueryChange: (query: string) => void;
  groups: readonly PaletteGroup[];
  empty: (query: string) => string;
}) {
  const copy: PaletteCopy = {
    title: label,
    search: label,
    placeholder: label,
    cancel: "Cancel",
    escape: "Esc",
    empty,
    current: "Current",
  };
  const options = new Map(groups.flatMap((group) => group.items).map((item) => [item.id, item]));
  return (
    <QueryOf onQueryChange={onQueryChange} groups={groups}>
      <KitPalette
        copy={copy}
        open={open}
        onOpenChange={(next) => {
          if (next) {
            onQueryChange("");
          }
          onOpenChange(next);
        }}
        groups={kitGroups(groups, query)}
        onRun={(id) => {
          options.get(id)?.choose();
        }}
      />
    </QueryOf>
  );
}

// Until the kit takes the query and shows the groups as given (kit-v0.2.2),
// the query is read from the palette's input as it bubbles, and each option
// carries it as a keyword so the kit's own filter keeps every result. The kit
// picks its highlight as the query changes, before SlipStream's results for it
// arrive, so results that land on no highlight get the top one.
function QueryOf({
  onQueryChange,
  groups,
  children,
}: {
  onQueryChange: (query: string) => void;
  groups: readonly PaletteGroup[];
  children: ReactNode;
}) {
  const input = useRef<HTMLInputElement | null>(null);
  useEffect(() => {
    const field = input.current;
    if (field?.isConnected !== true || groups.every((group) => group.items.length === 0)) {
      return;
    }
    const active = field.getAttribute("aria-activedescendant");
    if (active === null || document.querySelector(`[id="${CSS.escape(active)}"]`) === null) {
      field.dispatchEvent(new KeyboardEvent("keydown", { key: "ArrowDown", bubbles: true }));
    }
  }, [groups]);
  return (
    <span
      className="contents"
      onInput={(event: { target: EventTarget }) => {
        if (event.target instanceof HTMLInputElement) {
          input.current = event.target;
          onQueryChange(event.target.value);
        }
      }}
    >
      {children}
    </span>
  );
}

const kitGroups = (groups: readonly PaletteGroup[], query: string): KitGroup[] =>
  groups.map((group) => ({
    id: group.label,
    label: group.label,
    items: group.items.map((item) => ({
      id: item.id,
      label: item.label,
      keywords: [query],
      ...(item.meta !== undefined && { detail: item.meta }),
      ...(item.poster !== undefined && {
        lead: {
          kind: "poster",
          art: item.poster === null ? null : imageArtwork(sized(item.poster, "small")),
        } as const,
      }),
    })),
  }));
