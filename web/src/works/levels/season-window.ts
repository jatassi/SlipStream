import { useCallback, useEffect, useState } from "react";

import { useShellSlots } from "../../shell/page";
import { usePageScrollMargin, usePageVirtualizer } from "../../shell/page-scroll";
import type { SeasonRowProps, SeasonWindow } from "../../ui/work";
import type { LevelRow } from "./rows";

/** How far past the view a season's rows draw, so a scroll meets rows already there. */
const nearMargin = "800px 0px";

/** Whether the element sits within a screen or so of what the page shows. */
function useNear(element: HTMLElement | null): boolean {
  const { scroller } = useShellSlots();
  const [near, setNear] = useState(false);
  useEffect(() => {
    const observer = new IntersectionObserver(
      ([entry]) => {
        setNear(entry?.isIntersecting ?? false);
      },
      { root: scroller, rootMargin: nearMargin },
    );
    if (element !== null) {
      observer.observe(element);
    }
    return () => {
      observer.disconnect();
    };
  }, [element, scroller]);
  return near && element !== null;
}

function rowHeight(phone: boolean, row: LevelRow | undefined, targets: number): number {
  if (!phone) {
    return 52;
  }
  return row?.kind === "item" ? 72 + targets * 44 : 72;
}

export function useWindow(rows: readonly LevelRow[], phone: boolean, cells: number) {
  const { target, margin } = usePageScrollMargin<HTMLElement>();
  // The open season's body as the kit hands it over, null while the season is closed.
  const [body, setBody] = useState<HTMLElement | null>(null);
  const near = useNear(body);
  const estimateSize = useCallback(
    (index: number) => rowHeight(phone, rows[index], cells),
    [rows, phone, cells],
  );
  const getItemKey = useCallback((index: number) => rows[index]?.key ?? index, [rows]);
  const { virtualizer, items, size } = usePageVirtualizer({
    count: rows.length,
    estimateSize,
    overscan: 6,
    scrollMargin: margin,
    getItemKey,
    enabled: near,
  });
  const bodyRef = useCallback(
    (node: HTMLElement | null) => {
      target(node);
      setBody(node);
    },
    [target],
  );
  const first = items[0]?.index ?? 0;
  const rowProps = (_: LevelRow, at: number): SeasonRowProps => {
    const item = items[at];
    return {
      ref: virtualizer.measureElement,
      "data-index": String(first + at),
      style: {
        transform: `translateY(${(item?.start ?? 0) - virtualizer.options.scrollMargin}px)`,
      },
    };
  };
  // A season far from the view draws no rows, but keeps their room so the seasons after it stay put.
  const height = near ? size : rows.reduce((sum, _, index) => sum + estimateSize(index), 0);
  const window: SeasonWindow = { height, count: rows.length, first, ref: bodyRef };
  return {
    shown: items.flatMap(({ index }) => rows.slice(index, index + 1)),
    window,
    rowProps,
  };
}
