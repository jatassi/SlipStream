import { useEffect } from "react";
import { createRoot } from "react-dom/client";
import { onTestFinished } from "vitest";

import { useFieldSource } from "../ui/artwork";

let shown = "neutral";

function Probe() {
  const source = useFieldSource();
  useEffect(() => {
    shown = source;
  }, [source]);
  return null;
}

/** Reads which image route tints the kit's field, or "neutral", for expect.poll. */
export function watchTint(): () => string {
  const container = document.createElement("div");
  document.body.append(container);
  const root = createRoot(container);
  root.render(<Probe />);
  onTestFinished(() => {
    root.unmount();
    container.remove();
  });
  return () => shown;
}
