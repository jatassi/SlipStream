import { Collapsible, CollapsiblePanel, CollapsibleTrigger } from "@jatassi/kit";
import { type ReactNode, useId } from "react";

/**
 * A card whose title opens and closes its body. The header keeps aside, such
 * as a count and a switch, in reach while the body is closed.
 */
export function DisclosureCard({
  title,
  open,
  onOpenChange,
  aside,
  children,
}: {
  title: string;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  aside?: ReactNode;
  children: ReactNode;
}) {
  const titleId = useId();
  return (
    <section
      aria-labelledby={titleId}
      className="overflow-hidden rounded-card bg-lift-content ring-1 ring-line ring-inset"
    >
      <Collapsible open={open} onOpenChange={onOpenChange}>
        <div className="flex min-h-11 items-center gap-3 px-2">
          <h3 id={titleId} className="min-w-0 flex-1 font-title text-text">
            <CollapsibleTrigger>{title}</CollapsibleTrigger>
          </h3>
          {aside}
        </div>
        <CollapsiblePanel className="border-t border-line">{children}</CollapsiblePanel>
      </Collapsible>
    </section>
  );
}
