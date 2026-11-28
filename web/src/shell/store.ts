import { useSyncExternalStore } from "react";

export type Store<S, E> = {
  readonly getSnapshot: () => S;
  readonly subscribe: (listener: () => void) => () => void;
  readonly dispatch: (event: E) => void;
  readonly reset: () => void;
};

/** A client-side store over a pure reducer, for `useSyncExternalStore`. */
export function createStore<S, E>(reducer: (state: S, event: E) => S, initial: S): Store<S, E> {
  let state = initial;
  const listeners = new Set<() => void>();
  const become = (next: S) => {
    if (next === state) {
      return;
    }
    state = next;
    for (const listener of listeners) {
      listener();
    }
  };
  return {
    getSnapshot: () => state,
    subscribe: (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    dispatch: (event) => {
      become(reducer(state, event));
    },
    reset: () => {
      become(initial);
    },
  };
}

const pageResets = new Set<() => void>();

/**
 * Names how a piece of module state goes back to how a page load finds it.
 * Component tests run one after another in one page, and resetPage between
 * them stands in for the load.
 */
export function resetsWithPage(reset: () => void): void {
  pageResets.add(reset);
}

export function resetPage(): void {
  for (const reset of pageResets) {
    reset();
  }
}

/** A store that lives as long as the page, declared once at module level. */
export function createPageStore<S, E>(reducer: (state: S, event: E) => S, initial: S): Store<S, E> {
  const store = createStore(reducer, initial);
  resetsWithPage(store.reset);
  return store;
}

export type Flag = {
  readonly set: (value: boolean) => void;
  readonly get: () => boolean;
  readonly useValue: () => boolean;
};

/** A page-long boolean, false until set. */
export function createFlag(): Flag {
  const store = createPageStore((_: boolean, next: boolean) => next, false);
  return {
    set: store.dispatch,
    get: store.getSnapshot,
    useValue: () => useSyncExternalStore(store.subscribe, store.getSnapshot),
  };
}
