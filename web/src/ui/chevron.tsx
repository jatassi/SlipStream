import { Icon } from "./icon";

export function Chevron() {
  return (
    <Icon
      icon="chevron-right"
      className="shrink-0 transition-[rotate] duration-(--t-state) ease-kit group-data-open:rotate-90 motion-reduce:transition-none"
    />
  );
}
