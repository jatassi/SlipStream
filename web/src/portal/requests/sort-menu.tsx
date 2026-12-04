import type { ListMyRequestsSort } from "../../api/gen/model";
import { Button } from "../../ui/button";
import { IconButton } from "../../ui/icon-button";
import { Menu } from "../../ui/menu";
import { useShell } from "../../ui/shell-context";
import { sorts } from "./lists";

/**
 * The order of the rows, as a quiet menu. On desktop it names the order in
 * use; on a phone it is an icon, so the views keep the width.
 */
export function SortMenu({
  sort,
  onSort,
}: {
  sort: ListMyRequestsSort;
  onSort: (sort: ListMyRequestsSort) => void;
}) {
  const phone = useShell() === "phone";
  const current = sorts.find(({ value }) => value === sort) ?? sorts[0];
  return (
    <Menu
      label="Sort by"
      trigger={
        phone ? (
          <IconButton icon="sort" label={`Sort by ${current.label.toLowerCase()}`} />
        ) : (
          <Button look="ghost" size="small" icon="sort">
            {current.label}
          </Button>
        )
      }
      items={sorts.map(({ value, label }) => ({
        kind: "toggle",
        label,
        checked: value === sort,
        onCheckedChange: () => {
          onSort(value);
        },
      }))}
    />
  );
}
