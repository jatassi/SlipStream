import { Bell } from "../../notifications/bell";
import { useAccount } from "../../session/session";
import { IconButton } from "../../ui/icon-button";
import { Avatar } from "../account";
import { openPalette } from "../palette-state";
import { openMore } from "./more-state";
import type { TabAction } from "./tab-bar";

export const adminTabActions: readonly TabAction[] = [
  { label: "Search", icon: "search", onPress: openPalette },
  { label: "More", icon: "more", onPress: openMore },
];

export function AdminBarActions() {
  const { displayName } = useAccount();
  return (
    <>
      <IconButton icon="search" label="Search" onClick={openPalette} />
      <Bell />
      <button
        type="button"
        aria-label="Account"
        onClick={openMore}
        className="grid size-11 place-items-center rounded-pill"
      >
        <Avatar name={displayName} />
      </button>
    </>
  );
}
