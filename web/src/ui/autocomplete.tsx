import {
  Autocomplete as KitAutocomplete,
  type AutocompleteProps as KitProps,
  type AutocompleteRow as KitRow,
  imageArtwork,
} from "@jatassi/kit";
import type { ReactNode } from "react";

import { sized } from "./artwork";

/** A suggestion, led by its poster route; null for a Work with none. */
export type AutocompleteRow = Omit<KitRow, "art"> & { readonly poster: string | null };

export type AutocompleteGroup<R extends AutocompleteRow> = {
  readonly key: string;
  readonly label: string;
  readonly rows: readonly R[];
  readonly note?: ReactNode;
};

type Props<R extends AutocompleteRow> = Omit<KitProps, "groups" | "onPick"> & {
  groups: readonly AutocompleteGroup<R>[];
  onPick: (row: R) => void;
};

/**
 * The kit's grouped search field: suggestions float under it, and on a phone
 * `fills: "page"` fills the screen under it. Enter with no row chosen submits.
 */
export function Autocomplete<R extends AutocompleteRow>({ groups, onPick, ...field }: Props<R>) {
  const picks = new Map<KitRow, R>();
  const kitGroups = groups.map((group) => ({
    ...group,
    rows: group.rows.map((row) => {
      const kitRow = {
        ...row,
        art: row.poster === null ? null : imageArtwork(sized(row.poster, "small")),
      };
      picks.set(kitRow, row);
      return kitRow;
    }),
  }));
  return (
    <KitAutocomplete
      {...field}
      groups={kitGroups}
      onPick={(row) => {
        const picked = picks.get(row);
        if (picked) onPick(picked);
      }}
    />
  );
}
