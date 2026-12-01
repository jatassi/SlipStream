import { Icon as KitIcon, type IconName } from "@jatassi/kit";

export type { IconName };

/** The kit's 16 px icon, hidden from screen readers. Only a navigation row takes 20. */
export function Icon({
  icon,
  size = 16,
  className,
}: {
  icon: IconName;
  size?: 16 | 20;
  className?: string;
}) {
  return <KitIcon name={icon} size={size} className={className} />;
}
