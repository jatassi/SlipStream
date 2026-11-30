import type { SettingField } from "./settingField.ts";

export interface UpdatesUpdateSettings {
  /** Whether SlipStream installs updates itself, which versions it installs and how long it waits after one is published */
  settings: SettingField[];
}
