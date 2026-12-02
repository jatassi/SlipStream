import { useLayoutEffect, useState } from "react";

/** An element's width, kept current as its container reflows. */
export function useWidth<E extends HTMLElement>() {
  const [element, setElement] = useState<E | null>(null);
  const [width, setWidth] = useState(0);
  useLayoutEffect(() => {
    const observer = new ResizeObserver(([entry]) => {
      setWidth(entry?.contentRect.width ?? 0);
    });
    if (element !== null) {
      observer.observe(element);
    }
    return () => {
      observer.disconnect();
    };
  }, [element]);
  return { target: setElement, width };
}
