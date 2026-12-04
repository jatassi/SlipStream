import type { ReactNode } from "react";

import { Tray, flushInTray } from "../ui/tray";

/**
 * Request rows in a tray, at the reading width so a row's stage sits near its
 * title, and flush with the tray's edges, as every list of Requests draws them.
 */
export function RequestTray({
  title,
  count,
  children,
}: {
  title: string;
  count?: number;
  children: ReactNode;
}) {
  return (
    <Tray title={title} narrow {...(count !== undefined && { count })}>
      <div className={flushInTray}>{children}</div>
    </Tray>
  );
}
