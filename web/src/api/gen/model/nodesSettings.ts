import type { SettingDurationField } from "./settingDurationField.ts";
import type { SettingZoneField } from "./settingZoneField.ts";

export interface NodesSettings {
  joinCodeLifetime: SettingDurationField;
  offlineGrace: SettingDurationField;
  timeZone: SettingZoneField;
}
