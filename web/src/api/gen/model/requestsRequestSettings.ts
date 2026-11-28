import type { SettingField } from "./settingField.ts";

export interface RequestsRequestSettings {
  /** Take Requests and the default limit per Content Type, then the settings under Details */
  settings: SettingField[];
}
