import type { NotificationsMyConnectionShown } from "./notificationsMyConnectionShown.ts";
import type { NotificationsMyConnectionValues } from "./notificationsMyConnectionValues.ts";
import type { NotificationsStatus } from "./notificationsStatus.ts";

export interface NotificationsMyConnection {
  /** The switches it has on */
  events: string[];
  id: string;
  name: string;
  on: boolean;
  provider: string;
  /** The secret fields that have a value. Secrets are never returned */
  sealed: string[];
  /** A part of a secret value that is safe to show, such as a webhook URL's host */
  shown: NotificationsMyConnectionShown;
  status: NotificationsStatus;
  /** The provider's settings that aren't secret */
  values: NotificationsMyConnectionValues;
}
