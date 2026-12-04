import {
  type ReactNode,
  type RefObject,
  createContext,
  use,
  useCallback,
  useLayoutEffect,
  useRef,
} from "react";
import { createPortal } from "react-dom";

import { Skeleton, type SkeletonProps, skeletonBar } from "../ui/skeleton";
import { usePendingTitle, useRouteTitle } from "./titles";

/**
 * Where a page's heading and main action go. In the desktop shell the heading
 * opens the content and the action sits in the top bar. On a phone's top-level
 * page they share the large-title row, and a pushed page's title is in the
 * nav bar with its action at the head of the content.
 */
export type Heading =
  | { readonly kind: "content" }
  | { readonly kind: "large"; readonly onScrolledOut: (out: boolean) => void }
  | { readonly kind: "bar"; readonly onOwnTitle: (title: OwnTitleState) => void };

/** Whether a pushed page shows its own title at the top, and whether it has scrolled under the bar. */
export type OwnTitleState = "none" | "shown" | "out";

/**
 * The shell's places a page fills. The Inspector's column exists only in the
 * desktop shell; on phone an Inspector's content is a pushed page. The
 * scroller is the desktop panel that scrolls the page; on phone, and outside a
 * shell, the window scrolls and it is null.
 */
export type ShellSlots = {
  readonly action: HTMLElement | null;
  readonly inspector: HTMLElement | null;
  readonly scroller: HTMLElement | null;
  readonly heading: Heading;
};

export const ShellSlotsContext = createContext<ShellSlots>({
  action: null,
  inspector: null,
  scroller: null,
  heading: { kind: "content" },
});

/** The desktop panel's scroll-restoration id, which the router restores and resets. */
export const panelScroll = "panel";

export const useShellSlots = (): ShellSlots => use(ShellSlotsContext);

/**
 * `beside` sits on the title's line in the desktop shell, such as the tabs
 * that switch the page's view. On phone it goes under the large title, or
 * heads the content of a pushed page.
 */
export function Page({
  title,
  beside,
  action,
  children,
}: {
  title?: string;
  beside?: ReactNode;
  action?: ReactNode;
  children: ReactNode;
}) {
  const routeTitle = useRouteTitle();
  const slots = useShellSlots();
  return (
    <>
      <PageHead
        heading={slots.heading}
        title={title ?? routeTitle}
        beside={beside}
        action={action}
        actionSlot={slots.action}
      />
      {children}
    </>
  );
}

function PageHead({
  heading,
  title,
  beside,
  action,
  actionSlot,
}: {
  heading: Heading;
  title: string | undefined;
  beside: ReactNode;
  action: ReactNode;
  actionSlot: HTMLElement | null;
}) {
  if (heading.kind === "content") {
    return (
      <>
        {action !== undefined && actionSlot !== null && createPortal(action, actionSlot)}
        <div className="mb-6 flex flex-wrap items-center gap-x-6 gap-y-3">
          <h1 className="text-title font-title text-text">{title}</h1>
          {beside}
        </div>
      </>
    );
  }
  if (heading.kind === "large") {
    return (
      <>
        <div className="mt-1 mb-4 flex items-center justify-between gap-3">
          <LargeTitle title={title} onScrolledOut={heading.onScrolledOut} />
          {action}
        </div>
        {beside !== undefined && <div className="mb-4 flex flex-col gap-3">{beside}</div>}
      </>
    );
  }
  if (beside === undefined && action === undefined) {
    return null;
  }
  return (
    <div className="mb-4 flex flex-wrap items-center gap-3">
      {beside}
      {action !== undefined && <div className="ml-auto">{action}</div>}
    </div>
  );
}

const barHeight = 44;

/**
 * Reports whether the element has scrolled under the phone bar, measured
 * before the first paint so the title never shows twice, and "none" once it
 * unmounts.
 */
function useUnderBar(ref: RefObject<HTMLElement | null>, report: (state: OwnTitleState) => void) {
  useLayoutEffect(() => {
    const element = ref.current;
    if (element === null) {
      throw new Error("the title mounted without its element");
    }
    report(element.getBoundingClientRect().top < barHeight ? "out" : "shown");
    const observer = new IntersectionObserver(
      (entries) => {
        report(entries.at(-1)?.isIntersecting === false ? "out" : "shown");
      },
      { rootMargin: `-${barHeight}px 0px 0px 0px` },
    );
    observer.observe(element);
    return () => {
      observer.disconnect();
      report("none");
    };
  }, [ref, report]);
}

// The large title hands its words to the nav bar once it scrolls under it.
function LargeTitle({
  title,
  onScrolledOut,
}: {
  title: string | undefined;
  onScrolledOut: (out: boolean) => void;
}) {
  const ref = useRef<HTMLHeadingElement>(null);
  const report = useCallback(
    (state: OwnTitleState) => {
      onScrolledOut(state === "out");
    },
    [onScrolledOut],
  );
  useUnderBar(ref, report);
  return (
    <h1 ref={ref} className="min-w-0 text-large-title font-title text-text">
      {title}
    </h1>
  );
}

const titleBars: { readonly [K in Heading["kind"]]: string | undefined } = {
  content: "mb-6 text-title font-title",
  large: "mt-1 mb-4 text-large-title font-title",
  bar: undefined,
};

/**
 * A page's pending state: its title at once when the route names it, else a
 * bar in its place, then the skeleton of what loads.
 */
export function PagePending(props: SkeletonProps) {
  const title = usePendingTitle();
  const { heading } = useShellSlots();
  const bar = titleBars[heading.kind];
  return (
    <>
      {title === undefined ? (
        bar !== undefined && (
          <div aria-hidden="true" className={bar}>
            <span className={`h-[1lh] w-48 ${skeletonBar}`} />
          </div>
        )
      ) : (
        <PageHead
          heading={heading}
          title={title}
          beside={undefined}
          action={undefined}
          actionSlot={null}
        />
      )}
      <Skeleton {...props} />
    </>
  );
}

const ignore = () => {};

/**
 * A pushed page's own title block, such as a Work's hero, which holds the
 * page's h1. On a phone the bar shows the title only once the block's top
 * scrolls under it, so the title never shows twice.
 */
export function OwnTitle({ children }: { children: ReactNode }) {
  const { heading } = useShellSlots();
  const ref = useRef<HTMLSpanElement>(null);
  useUnderBar(ref, heading.kind === "bar" ? heading.onOwnTitle : ignore);
  return (
    <div className="flex flex-col">
      <span ref={ref} aria-hidden="true" />
      {children}
    </div>
  );
}
