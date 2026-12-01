import type { IconName } from "../ui/icon";
import { type UseNavigateResult, useNavigate } from "@tanstack/react-router";

import { type ShellKind, useShell } from "../ui/shell-context";
import { addLabel } from "../works/fields";
import { type NavRow, useAdminNav, useContentTypes } from "./nav";
import { useNodeSectionCommands } from "./node-sections";
import { restartSelf, useRestartSelf } from "./restart/use-restart-self";
import { askSignOut } from "./sign-out";
import { toggleSidebar } from "./sidebar-state";

export type CommandContext = {
  readonly navigate: UseNavigateResult<string>;
  readonly restart: () => void;
};

export type Command = {
  readonly id: string;
  readonly label: string;
  readonly meta?: string;
  readonly icon: IconName;
  readonly audience: NavRow["audience"];
  readonly shell?: ShellKind;
  readonly run: (context: CommandContext) => void;
};

const commands: readonly Command[] = [
  {
    id: "toggle-sidebar",
    label: "Toggle sidebar",
    icon: "sidebar",
    audience: "admin",
    shell: "desktop",
    run: toggleSidebar,
  },
  {
    id: "open-wanted",
    label: "Open Wanted",
    icon: "search",
    audience: "admin",
    run: ({ navigate }) => {
      void navigate({ to: "/library/wanted" });
    },
  },
  {
    id: "open-calendar",
    label: "Open Calendar",
    icon: "calendar",
    audience: "admin",
    run: ({ navigate }) => {
      void navigate({ to: "/library/calendar" });
    },
  },
  {
    id: "new-signup-link",
    label: "New Signup link",
    icon: "link",
    audience: "admin",
    run: ({ navigate }) => {
      void navigate({ to: "/accounts", search: { newLink: true } });
    },
  },
  {
    id: "your-account",
    label: "Your Account",
    icon: "user",
    audience: "admin",
    run: ({ navigate }) => {
      void navigate({ to: "/account" });
    },
  },
  {
    id: "add-passkey",
    label: "Add a passkey",
    icon: "fingerprint-add",
    audience: "admin",
    run: ({ navigate }) => {
      void navigate({ to: "/account", search: { add: "passkey" } });
    },
  },
  {
    id: "restart",
    label: restartSelf.label,
    icon: restartSelf.icon,
    audience: "admin",
    run: ({ restart }) => {
      restart();
    },
  },
  {
    id: "sign-out",
    label: "Sign out",
    icon: "logout",
    audience: "admin",
    run: askSignOut,
  },
];

function useGoToCommands(): Command[] {
  return useAdminNav().flatMap((row) => {
    const goToRow: Command = {
      id: `go-${row.id}`,
      label: `Go to ${row.label}`,
      icon: row.icon,
      audience: row.audience,
      run: ({ navigate }) => {
        void navigate({ to: row.to });
      },
    };
    return [goToRow].concat(
      row.children.map((child) => ({
        id: `go-${row.id}-${child.id}`,
        label: `Go to ${child.label}`,
        meta: row.label,
        icon: child.icon,
        audience: row.audience,
        run: ({ navigate }: CommandContext) => {
          void navigate({ to: child.to, params: child.params });
        },
      })),
    );
  });
}

function useAddCommands(): Command[] {
  return useContentTypes()
    .filter((type) => type.enabled)
    .map((type) => ({
      id: `add-${type.id}`,
      label: addLabel(type),
      icon: "plus",
      audience: "admin",
      run: ({ navigate }) => {
        void navigate({ to: "/add", search: { contentType: type.id } });
      },
    }));
}

export function useCommandContext(): CommandContext {
  return { navigate: useNavigate(), restart: useRestartSelf() };
}

export function useAdminCommands(): Command[] {
  const shell = useShell();
  return [
    ...useGoToCommands(),
    ...useNodeSectionCommands(),
    ...useAddCommands(),
    ...commands,
  ].filter(
    (command) =>
      command.audience === "admin" && (command.shell === undefined || command.shell === shell),
  );
}
