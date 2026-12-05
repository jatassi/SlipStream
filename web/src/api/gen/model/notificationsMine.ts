import type { NotificationsMemberSwitch } from "./notificationsMemberSwitch.ts";
import type { NotificationsMyConnection } from "./notificationsMyConnection.ts";
import type { NotificationsMyEmail } from "./notificationsMyEmail.ts";

export interface NotificationsMine {
  /** By name */
  connections: NotificationsMyConnection[];
  email: NotificationsMyEmail;
  mailSetUp: boolean;
  /** In the order Your Account shows them */
  switches: NotificationsMemberSwitch[];
}
