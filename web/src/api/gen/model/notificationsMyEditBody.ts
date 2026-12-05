import type { NotificationsMyEditBodySecrets } from "./notificationsMyEditBodySecrets.ts";
import type { NotificationsMyEditBodyValues } from "./notificationsMyEditBodyValues.ts";

export interface NotificationsMyEditBody {
  /**
   * Switches
   * @nullable
   */
  events?: string[] | null;
  /** @nullable */
  name?: string | null;
  /** @nullable */
  on?: boolean | null;
  /** A secret to replace. Left out or empty keeps it; null removes an optional one. Write-only */
  secrets?: NotificationsMyEditBodySecrets;
  /** Settings to change, by key; the others keep their values */
  values?: NotificationsMyEditBodyValues;
}
