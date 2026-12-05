import type { LiveEventNotificationsMyChangedEvent } from "./liveEventNotificationsMyChangedEvent.ts";
import type { NotificationsMyChanged } from "./notificationsMyChanged.ts";

export interface LiveEventNotificationsMyChanged {
  event: LiveEventNotificationsMyChangedEvent;
  data: NotificationsMyChanged;
}
