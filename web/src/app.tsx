import { type QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  type AnyRoute,
  RouterProvider,
  type RouterHistory,
  createBrowserHistory,
} from "@tanstack/react-router";
import { z } from "zod";

import { LiveSessionEnded } from "./api/gen/zod/slipStream.schemas.zod";
import { type Regates, createQueryClient } from "./api/query-client";
import { routeTransitions } from "./app/route-transition";
import { type LiveStream, createLiveStream } from "./live/stream";
import type { SessionEndReason } from "./live/types";
import { createAppRouter } from "./router";
import { refreshSession, sessionQuery, statusQuery } from "./session/session";

const SessionEnded = LiveSessionEnded.extend({ type: z.literal("session-ended") });

export type AppInstance = ReturnType<typeof createApp>;

type Parts = {
  queryClient: QueryClient;
  router: ReturnType<typeof createAppRouter>;
  live: LiveStream;
  held: () => boolean;
};

// The pages that show a session. A tab whose session read already came back
// signed out still follows the others to Sign in from one of these, and stays
// put anywhere else.
const sessionPages = new Set<string>(["/_app", "/portal", "/new-pin", "/setup_/$step"]);

function end({ queryClient, router, live, held }: Parts, reason: SessionEndReason): boolean {
  if (held()) {
    return false;
  }
  const session = queryClient.getQueryData(sessionQuery.queryKey);
  const onSessionPage = router
    .matchRoutes(router.state.location.pathname, router.state.location.search)
    .some(({ routeId }) => sessionPages.has(routeId));
  if (session === undefined || (session === null && !onSessionPage)) {
    return false;
  }
  const { href } = router.state.location;
  live.stop();
  queryClient.clear();
  void router.navigate({
    to: "/sign-in",
    search: reason === "expired" ? { reason, redirect: href } : { reason },
    replace: true,
  });
  return true;
}

// The stream has stopped itself. The gate reads the session again and sends
// the tab where the Account may now go, whose layout reconnects the stream.
// Resetting rather than clearing the cache refetches what stays on screen,
// whose observers clear() would leave on the removed queries. A session read
// already in flight began before the change, so it is canceled, not joined.
async function regate({ queryClient, router }: Parts) {
  await queryClient.cancelQueries({ queryKey: sessionQuery.queryKey });
  await refreshSession(queryClient);
  await router.invalidate();
  await queryClient.resetQueries();
}

// A page's read answered superseded, because this Controller was replaced
// while the tab was open, or controller_moving, because it paused to change
// machines. The gate reads the status again and opens that problem's page.
async function regateTo({ queryClient, router }: Parts, page: "/superseded" | "/moving") {
  if (router.state.location.pathname === page) {
    return;
  }
  await queryClient.refetchQueries({ queryKey: statusQuery.queryKey });
  await router.invalidate();
}

const regatesOf = (parts: () => Parts): Regates => ({
  superseded: () => {
    void regateTo(parts(), "/superseded");
  },
  moving: () => {
    void regateTo(parts(), "/moving");
  },
});

// Under the dev server Vite serves every module as its own file.
function prefetchPages(router: Parts["router"]): () => void {
  if (!import.meta.env.PROD) {
    return () => {};
  }
  const stop = router.subscribe("onResolved", () => {
    stop();
    const routes: readonly AnyRoute[] = Object.values(router.routesById);
    const loads = routes.flatMap((route) => route.options.component?.preload?.() ?? []);
    void Promise.allSettled(loads).then(() => performance.mark("pages-prefetched"));
  });
  return stop;
}

function sessionHolds() {
  let holds = 0;
  return {
    held: () => holds > 0,
    hold: () => {
      holds += 1;
      let released = false;
      return () => {
        if (!released) {
          released = true;
          holds -= 1;
        }
      };
    },
  };
}

// Another tab's ended session ends this one too.
function followOtherTabs(channel: BroadcastChannel, parts: Parts) {
  channel.addEventListener("message", (message: MessageEvent<unknown>) => {
    const parsed = SessionEnded.safeParse(message.data);
    if (parsed.success) {
      end(parts, parsed.data.reason);
    }
  });
}

export function createApp(history: RouterHistory = createBrowserHistory()) {
  const channel = new BroadcastChannel("slipstream-session");
  const transitions = routeTransitions(history);
  const queryClient = createQueryClient(
    () => {
      endSession("expired");
    },
    regatesOf(() => parts),
  );
  const live = createLiveStream({
    queryClient,
    onSessionEnded: endSession,
    onAccessChanged: () => {
      void regate(parts);
    },
  });
  const holds = sessionHolds();
  const router = createAppRouter(
    { queryClient, live, endSession, holdSession: holds.hold },
    history,
    transitions.types,
  );
  const parts: Parts = { queryClient, router, live, held: holds.held };
  const stopPrefetch = prefetchPages(router);

  function endSession(reason: SessionEndReason) {
    if (end(parts, reason)) {
      // oxlint-disable-next-line unicorn/require-post-message-target-origin -- a BroadcastChannel has no target origin
      channel.postMessage({ type: "session-ended", reason } satisfies z.input<typeof SessionEnded>);
    }
  }

  followOtherTabs(channel, parts);

  return {
    queryClient,
    router,
    live,
    endSession,
    dispose: () => {
      live.stop();
      stopPrefetch();
      channel.close();
      transitions.dispose();
    },
  };
}

export function App({ app }: { app: AppInstance }) {
  return (
    <QueryClientProvider client={app.queryClient}>
      <RouterProvider router={app.router} />
    </QueryClientProvider>
  );
}
