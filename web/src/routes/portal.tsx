import { Outlet, createFileRoute } from "@tanstack/react-router";
import type { ComponentType, ReactNode } from "react";

import { loadMemberContext } from "../portal/context";
import { loadPortalMine } from "../portal/mine";
import { MemberBell } from "../portal/notifications/member-feed";
import { ReadyToast } from "../portal/ready-toast";
import { requireEntry } from "../session/gate";
import { NotFound, ShellError } from "../shell/errors";
import { portalNav, portalRows } from "../shell/nav";
import { PhoneFrame } from "../shell/phone/frame";
// oxlint-disable-next-line import/max-dependencies -- the portal layout gates, loads the Requests lists and the Member context every page and the search field read, and frames both shells with the bell
import { PortalDesktop } from "../shell/portal/desktop";
import { SessionDialogs } from "../shell/session-dialogs";
import { type ShellKind, useShell } from "../ui/shell-context";

export const Route = createFileRoute("/portal")({
  beforeLoad: async ({ context, location }) => {
    await requireEntry(context, "portal", location);
    await context.live.connect();
  },
  loader: ({ context }) =>
    Promise.all([loadPortalMine(context.queryClient), loadMemberContext(context.queryClient)]),
  component: () => (
    <PortalFrame>
      <Outlet />
    </PortalFrame>
  ),
  errorComponent: ShellError,
  notFoundComponent: () => (
    <PortalFrame>
      <NotFound home={portalNav[0]} />
    </PortalFrame>
  ),
});

function PortalPhone({ children }: { children: ReactNode }) {
  return (
    <PhoneFrame rows={portalRows} barActions={<MemberBell />} tabActions={[]}>
      {children}
    </PhoneFrame>
  );
}

const shells: { readonly [S in ShellKind]: ComponentType<{ children: ReactNode }> } = {
  desktop: PortalDesktop,
  phone: PortalPhone,
};

function PortalFrame({ children }: { children: ReactNode }) {
  const Shell = shells[useShell()];
  return (
    <div className="isolate">
      <Shell>{children}</Shell>
      <SessionDialogs />
      <ReadyToast />
    </div>
  );
}
