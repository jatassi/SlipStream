import { Collapsible, CollapsiblePanel, CollapsibleTrigger } from "@jatassi/kit";
import type { ReactNode } from "react";
import "./rows.css";

export function ExpandList({ label, children }: { label: string; children: ReactNode }) {
  return (
    <ul aria-label={label} className="@container rounded-card bg-panel ring-1 ring-line ring-inset">
      {children}
    </ul>
  );
}

export function ExpandRow({ head, children }: { head: ReactNode; children: ReactNode }) {
  return (
    <li className="first:rounded-t-card last:rounded-b-card not-first:shadow-[inset_0_1px_0_var(--line)]">
      <Collapsible>
        <CollapsibleTrigger className="min-h-(--row-height-two) rounded-[inherit] py-2.5 text-body font-body">
          <span className="flex min-w-0 items-center gap-3">{head}</span>
        </CollapsibleTrigger>
        <CollapsiblePanel className="px-4 pb-3">{children}</CollapsiblePanel>
      </Collapsible>
    </li>
  );
}
