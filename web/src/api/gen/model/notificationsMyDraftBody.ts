import type { NotificationsMyDraftBodySecrets } from "./notificationsMyDraftBodySecrets.ts";
import type { NotificationsMyDraftBodyValues } from "./notificationsMyDraftBodyValues.ts";

export interface NotificationsMyDraftBody {
  /**
   * Switches; left out, every switch that starts on
   * @nullable
   */
  events?: string[] | null;
  /** @maxLength 100 */
  name: string;
  on?: boolean;
  /** One of the ids listMyNotificationProviders lists */
  provider: string;
  /** The secret settings by key. Write-only */
  secrets?: NotificationsMyDraftBodySecrets;
  /** The provider's settings that aren't secret, by key */
  values?: NotificationsMyDraftBodyValues;
}
