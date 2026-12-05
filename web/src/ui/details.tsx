import { Collapsible, CollapsiblePanel, CollapsibleTrigger } from "@jatassi/kit";
import type { ReactNode } from "react";

export function Details({
  label = "Details",
  summary,
  action,
  open,
  onOpenChange,
  fields = false,
  wide = false,
  children,
}: {
  /** The disclosure's own words, such as Other choices; Details when it holds the machinery. */
  label?: string;
  /** The plain-language sentence it leads with; left out where the row it sits in already says it. */
  summary?: ReactNode;
  action?: ReactNode;
  open?: boolean;
  onOpenChange?: (open: boolean) => void;
  /** Holds form fields: the panel takes the form's width and keeps them mounted while closed, so each keeps its value and error. */
  fields?: boolean;
  /** The panel takes the full width, as a list beside full-width lists does. */
  wide?: boolean;
  children: ReactNode;
}) {
  return (
    <Collapsible
      {...(open !== undefined && { open })}
      {...(onOpenChange && { onOpenChange })}
      className="flex flex-col items-start gap-1 text-body text-text"
    >
      {summary !== undefined && <p>{summary}</p>}
      {action}
      <CollapsibleTrigger className="-mx-3 w-auto text-muted hover:text-text">
        {label}
      </CollapsibleTrigger>
      <CollapsiblePanel
        keepMounted={fields}
        className={`max-w-full text-muted ${fields || wide ? "self-stretch" : ""}`}
      >
        {children}
      </CollapsiblePanel>
    </Collapsible>
  );
}
