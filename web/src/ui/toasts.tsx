import { Toasts as KitToasts } from "@jatassi/kit";
import { useSyncExternalStore } from "react";

const gap = 8;

let clear = 0;
const readers = new Set<() => void>();

function keepClear(next: number) {
  if (next === clear) {
    return;
  }
  clear = next;
  for (const reader of readers) {
    reader();
  }
}

const subscribe = (reader: () => void) => {
  readers.add(reader);
  return () => {
    readers.delete(reader);
  };
};

export function Toasts() {
  const bottom = useSyncExternalStore(subscribe, () => clear);
  return <KitToasts label="Messages" dismissLabel="Dismiss" clear={bottom} />;
}

function scrollport(element: HTMLElement): HTMLElement {
  for (let parent = element.parentElement; parent !== null; parent = parent.parentElement) {
    if (/auto|scroll/u.test(getComputedStyle(parent).overflowY)) {
      return parent;
    }
  }
  return document.documentElement;
}

function follow(bar: HTMLElement): () => void {
  const port = scrollport(bar);
  const measure = () => {
    const inset = Number(getComputedStyle(bar).bottom.replace("px", ""));
    const stuckTop = port.getBoundingClientRect().bottom - inset - bar.offsetHeight;
    keepClear(Math.ceil(window.innerHeight - stuckTop + gap));
  };
  measure();
  const observer = new ResizeObserver(measure);
  observer.observe(bar);
  observer.observe(port);
  return () => {
    observer.disconnect();
    keepClear(0);
  };
}

/**
 * A ref for a bar stuck to the bottom of its scrollport: while it is
 * mounted the toasts rise above it, so they never cover its buttons.
 */
export const clearOfToasts = (bar: HTMLElement | null) => (bar === null ? undefined : follow(bar));
