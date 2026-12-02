import { panelScroll } from "../shell/page";

/** Scrolls what scrolls the page: the desktop shell's panel, else the window. */
export function scrollPageBy(top: number) {
  const panel = document.querySelector(`[data-scroll-restoration-id="${panelScroll}"]`);
  (panel ?? window).scrollBy(0, top);
}
