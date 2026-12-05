import { Tray as KitTray } from "@jatassi/kit";
import { type ReactNode, createContext, use } from "react";

const InTray = createContext(false);

/** True inside a Tray's body, where a group of rows sits flush instead of on its own card. */
export const useInTray = (): boolean => use(InTray);

/** A group of rows inside a Tray's body reaches its edges, with a hairline above when content comes before it. */
export const flushInTray =
  "-mx-4 first:-mt-4 last:-mb-4 not-first:shadow-[inset_0_1px_0_var(--line)]";

/**
 * One collection or one group of settings, on the kit's tray: a header band
 * with the title, its count and its action, and the content below. The kit
 * makes the tray a region named by its title, here an h2.
 */
export function Tray({
  id,
  title,
  count,
  action,
  footer,
  narrow = false,
  children,
}: {
  id?: string;
  /** Caps the tray at the reading width, for rows whose facts sit near their title. */
  narrow?: boolean;
  title: string;
  count?: number;
  action?: ReactNode;
  footer?: ReactNode;
  children: ReactNode;
}) {
  return (
    <KitTray
      id={id}
      className={`scroll-mt-page-y phone:scroll-mt-20 [section+&]:mt-6 ${narrow ? "max-w-narrow" : ""}`}
      title={<h2 className="text-(length:inherit) font-[inherit] whitespace-normal">{title}</h2>}
      count={count}
      actions={action}
      footer={footer}
    >
      <InTray value>
        <div className="flex flex-col items-stretch gap-3 p-4">{children}</div>
      </InTray>
    </KitTray>
  );
}
