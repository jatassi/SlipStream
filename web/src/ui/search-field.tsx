import { Input } from "@jatassi/kit";

import { Icon } from "./icon";

export function SearchField({
  label,
  value,
  onValueChange,
  placeholder,
  className = "",
}: {
  label: string;
  value: string;
  onValueChange: (value: string) => void;
  placeholder?: string;
  className?: string;
}) {
  return (
    <Input
      type="search"
      aria-label={label}
      {...(placeholder !== undefined && { placeholder })}
      value={value}
      onValueChange={(next: string) => {
        onValueChange(next);
      }}
      end={<Icon icon="search" className="pointer-events-none text-muted" />}
      className={className}
    />
  );
}
