import {
  type PartialKeys,
  type VirtualizerOptions,
  observeWindowOffset,
  observeWindowRect,
  useVirtualizer,
  windowScroll,
} from "@tanstack/react-virtual";
import { useLayoutEffect, useState } from "react";

import { useShellSlots } from "./page";

type Options = PartialKeys<
  Omit<VirtualizerOptions<Element, Element>, "getScrollElement" | "initialOffset">,
  "observeElementRect" | "observeElementOffset" | "scrollToFn"
>;

// The window stands in for a scroll element where the window scrolls: on phone
// and outside a shell.
// oxlint-disable-next-line typescript/no-unsafe-type-assertion -- the window observers below read the window where an element goes
const theWindow = () => window as unknown as Element;
// oxlint-disable-next-line typescript/no-unsafe-type-assertion -- the window observers take a Window virtualizer, which reads the same options
const windowed = {
  observeElementRect: observeWindowRect,
  observeElementOffset: observeWindowOffset,
  scrollToFn: windowScroll,
} as unknown as Pick<
  VirtualizerOptions<Element, Element>,
  "observeElementRect" | "observeElementOffset" | "scrollToFn"
>;

/**
 * A virtualizer over what scrolls the page: the desktop panel, or the window
 * on phone. The items and total size are read here on every render, because
 * the virtualizer is one object whose answers change under the same identity,
 * which a compiled caller would otherwise keep from its first render.
 */
export function usePageVirtualizer(options: Options) {
  const { scroller } = useShellSlots();
  // oxlint-disable-next-line react/incompatible-library -- this hook holds the virtualizer so the compiler's bail-out stays here
  const virtualizer = useVirtualizer<Element, Element>({
    ...options,
    ...(scroller === null ? windowed : {}),
    getScrollElement: scroller === null ? theWindow : () => scroller,
    initialOffset: () => (scroller === null ? window.scrollY : scroller.scrollTop),
  });
  return {
    virtualizer,
    items: virtualizer.getVirtualItems(),
    size: virtualizer.getTotalSize(),
  };
}

/** Where an element starts in what scrolls the page, which a page virtualizer measures from. */
export function usePageScrollMargin<E extends HTMLElement>() {
  const { scroller } = useShellSlots();
  const [element, setElement] = useState<E | null>(null);
  const [margin, setMargin] = useState(0);
  useLayoutEffect(() => {
    const measure = () => {
      const top = element?.getBoundingClientRect().top ?? 0;
      setMargin(
        scroller === null
          ? top + window.scrollY
          : top - scroller.getBoundingClientRect().top + scroller.scrollTop,
      );
    };
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(scroller?.firstElementChild ?? document.body);
    return () => {
      observer.disconnect();
    };
  }, [element, scroller]);
  return { target: setElement, margin };
}
