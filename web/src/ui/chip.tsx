import type { ReactNode } from "react";

const looks = {
  fill: "bg-btn2",
  outline: "ring-1 ring-line-float ring-inset",
} as const;

export function Chip({
  look = "fill",
  children,
}: {
  look?: keyof typeof looks;
  children: ReactNode;
}) {
  return (
    <span
      className={`inline-flex h-6 items-center gap-1 rounded-pill px-2 text-chip whitespace-nowrap text-muted ${looks[look]}`}
    >
      {children}
    </span>
  );
}
