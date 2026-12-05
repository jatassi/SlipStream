import { type ReactNode, useId } from "react";

import { useShell } from "./shell-context";

const shellLook = {
  desktop: { section: "[section+&]:mt-6", title: "text-body font-title" },
  phone: { section: "[section+&]:mt-7", title: "text-title" },
} as const;

export function Section({
  id,
  title,
  chip,
  count,
  action,
  narrow = false,
  children,
}: {
  id?: string;
  /** Caps the section at the reading width, for a few lines of text and buttons. */
  narrow?: boolean;
  title: string;
  chip?: ReactNode;
  count?: number;
  action?: ReactNode;
  children: ReactNode;
}) {
  const look = shellLook[useShell()];
  const titleId = useId();
  return (
    <section
      id={id}
      aria-labelledby={titleId}
      className={`scroll-mt-page-y phone:scroll-mt-20 ${look.section} ${narrow ? "max-w-narrow" : ""}`}
    >
      <div className="mb-3 flex flex-wrap items-center gap-x-3 gap-y-2">
        <h2 className={`flex items-baseline gap-2 text-text ${look.title}`}>
          <span id={titleId}>{title}</span>
          {chip}
          {count !== undefined && (
            <span className="font-body text-muted tabular-nums">{count}</span>
          )}
        </h2>
        {action !== undefined && <div className="ml-auto">{action}</div>}
      </div>
      {children}
    </section>
  );
}
