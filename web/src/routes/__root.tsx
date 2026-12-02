import "../shell/motion.css";

import { HeadContent, Outlet, createRootRouteWithContext, useMatch } from "@tanstack/react-router";

import type { RouterContext } from "../router";
import { RootNotFound, ShellError } from "../shell/errors";
import { Startup } from "../shell/startup/startup";
import { documentTitle } from "../shell/titles";
import { useShell } from "../ui/shell-context";
import { Stage } from "../ui/stage";
import { Toasts } from "../ui/toasts";

export const Route = createRootRouteWithContext<RouterContext>()({
  head: ({ matches }) => ({ meta: [{ title: documentTitle(matches) }] }),
  component: Root,
  errorComponent: ShellError,
  notFoundComponent: RootNotFound,
});

function Root() {
  const shell = useShell();
  const inApp = useMatch({ from: "/_app", shouldThrow: false }) !== undefined;
  return (
    <>
      <HeadContent />
      <Stage />
      <Toasts />
      <Startup handOff={shell === "desktop" && inApp ? "view-transition" : "fade"} />
      <Outlet />
    </>
  );
}
