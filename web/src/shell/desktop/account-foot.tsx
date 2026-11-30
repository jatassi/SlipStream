import { UserCircleIcon } from "@hugeicons/core-free-icons";
import { useNavigate } from "@tanstack/react-router";

import { useAccount } from "../../session/session";
import { Menu } from "../../ui/menu";
import { Avatar, startupLabel, toPortal, useLeaveActions, useStartupOn } from "../account";

export function AccountFoot({ collapsed }: { collapsed: boolean }) {
  const account = useAccount();
  const navigate = useNavigate();
  const [startupOn, setStartupOn] = useStartupOn();
  const leave = useLeaveActions();
  return (
    <div className="shrink-0 px-2.5 pt-2 pb-3 shadow-[inset_0_1px_0_var(--line)]">
      <Menu
        label="Account"
        trigger={
          <button
            type="button"
            className={`flex w-full items-center gap-2.5 rounded-field p-1.5 text-left hover:bg-btn2 ${collapsed ? "justify-center" : ""}`}
          >
            <span className="sr-only">Account</span>
            <Avatar name={account.displayName} />
            {!collapsed && <AccountName name={account.displayName} />}
          </button>
        }
        items={[
          {
            label: "Your Account",
            icon: UserCircleIcon,
            onSelect: () => {
              void navigate({ to: "/account" });
            },
          },
          {
            label: toPortal.label,
            icon: toPortal.icon,
            onSelect: () => {
              void navigate({ to: toPortal.to });
            },
          },
          {
            kind: "toggle",
            label: startupLabel,
            checked: startupOn,
            onCheckedChange: setStartupOn,
          },
          "separator",
          ...leave,
        ]}
      />
    </div>
  );
}

function AccountName({ name }: { name: string }) {
  return (
    <span className="min-w-0 flex-1">
      <span className="block truncate text-body font-strong text-text">{name}</span>
      <span className="block text-small text-muted">Admin</span>
    </span>
  );
}
