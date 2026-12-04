import { adminFeed } from "../../notifications/admin-feed";
import { Bell } from "../../notifications/bell";
import { useAccount } from "../../session/session";
import { PhoneBarButton } from "../../ui/shell";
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
      <PhoneBarButton icon="search" label="Search" onClick={openPalette} />
      <Bell feed={adminFeed} />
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
