import type { HistoryAction, RouterHistory } from "@tanstack/history";

export type TransitionType = "push" | "pop";

const types: { readonly [A in HistoryAction]: TransitionType | null } = {
  PUSH: "push",
  FORWARD: "push",
  BACK: "pop",
  REPLACE: null,
  GO: null,
};

export const transitionTypeFor = (
  action: HistoryAction,
  popstate?: PopStateEvent,
): TransitionType | null => (popstate?.hasUAVisualTransition === true ? null : types[action]);

// TanStack Router keeps only a transition's updateCallbackDone, which reports a
// failed update. A browser that skips the animation, as Chromium does when it
// can't paint the new page within 4 seconds, rejects ready too, and left alone
// that rejection is unhandled though the page moved.
function observeSkips(): () => void {
  if (typeof document.startViewTransition !== "function") {
    return () => {};
  }
  const start = document.startViewTransition.bind(document);
  document.startViewTransition = (update) => {
    const transition = start(update);
    transition.ready.catch(() => {});
    return transition;
  };
  return () => {
    Reflect.deleteProperty(document, "startViewTransition");
  };
}

export function routeTransitions(history: RouterHistory) {
  const stopObserving = observeSkips();
  let popstate: PopStateEvent | undefined;
  let type: TransitionType | null = null;
  const onPopState = (event: PopStateEvent) => {
    popstate = event;
  };
  window.addEventListener("popstate", onPopState, { capture: true });
  const unsubscribe = history.subscribe(({ action }) => {
    const traversal = action.type === "BACK" || action.type === "FORWARD";
    type = transitionTypeFor(action.type, traversal ? popstate : undefined);
    popstate = undefined;
  });
  return {
    types: (): TransitionType[] | false => {
      const next = type;
      type = null;
      return next === null ? false : [next];
    },
    dispose: () => {
      stopObserving();
      window.removeEventListener("popstate", onPopState, { capture: true });
      unsubscribe();
    },
  };
}
