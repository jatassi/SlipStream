import type { NotificationsStatus } from "./notificationsStatus.ts";

export interface NotificationsMyEmail {
  /** The switches it has on */
  events: string[];
  status: NotificationsStatus;
}
