import type { ReactNode } from "react";
import { flushSync } from "react-dom";
import { createRoot } from "react-dom/client";
import { onTestFinished } from "vitest";

import type { ShellKind } from "../ui/shell-context";
import { forceDevice } from "../ui/stage";

export function renderKit(ui: ReactNode, { device = "desktop" }: { device?: ShellKind } = {}) {
  forceDevice(device);
  const container = document.createElement("div");
  document.body.append(container);
  const root = createRoot(container);
  flushSync(() => {
    root.render(ui);
  });
  onTestFinished(() => {
    root.unmount();
    container.remove();
    forceDevice(undefined);
  });
  return container;
}
