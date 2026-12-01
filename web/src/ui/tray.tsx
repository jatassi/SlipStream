import { Tray as KitTray } from "@jatassi/kit";
import { type ReactNode, createContext, use, useId } from "react";

const InTray = createContext(false);

/** True inside a Tray's body, where a group of rows sits flush instead of on its own card. */
export const useInTray = (): boolean => use(InTray);

/**
 * One collection or one group of settings, on the kit's tray: a header band
 * with the title, its count and its action, and the content below. The
 * section is a region named by its title, and its h2 reads the title and the
 * count, as a Section's does.
 */
export function Tray({
  id,
  title,
  count,
  action,
  children,
}: {
  id?: string;
  title: string;
  count?: number;
  action?: ReactNode;
  children: ReactNode;
}) {
  const titleId = useId();
  return (
    <section id={id} aria-labelledby={titleId} className="scroll-mt-20 [section+&]:mt-6">
      <KitTray
        title={
          <h2 className="text-(length:inherit) font-[inherit] whitespace-normal">
            <span id={titleId}>{title}</span>
            {count !== undefined && <span className="sr-only"> {count}</span>}
          </h2>
        }
        count={count}
        actions={action}
      >
        <InTray value>
          <div className="flex flex-col items-stretch gap-3 p-4">{children}</div>
        </InTray>
      </KitTray>
    </section>
  );
}
