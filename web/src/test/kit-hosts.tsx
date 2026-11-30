import { flushSync } from "react-dom";
import { createRoot } from "react-dom/client";

import { Tooltip } from "../ui/tooltip";

/** UI SDK's polite and assertive live regions, which it adds to the body on first use. */
export const isAnnouncer = (element: Element): boolean =>
  element instanceof HTMLElement && Object.hasOwn(element.dataset, "uiSdkAnnouncer");

/**
 * Readies the body as the kit leaves it for the page's life. The tooltips'
 * shared host goes in first, so a test page starts with it. The live regions
 * drop their status and alert roles, so a test's page-wide status or alert is
 * the page's own.
 */
export function mountKitHosts() {
  const root = createRoot(document.createElement("div"));
  flushSync(() => {
    root.render(
      <Tooltip label="Tip">
        <button type="button">Tip</button>
      </Tooltip>,
    );
  });
  root.unmount();
  new MutationObserver((changes) => {
    for (const added of changes.flatMap((change) => [...change.addedNodes])) {
      if (added instanceof Element && isAnnouncer(added)) {
        added.removeAttribute("role");
      }
    }
  }).observe(document.body, { childList: true });
}
