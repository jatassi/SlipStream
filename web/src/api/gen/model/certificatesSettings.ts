import type { SettingField } from "./settingField.ts";

export interface CertificatesSettings {
  /** Renew share, and for files how early Health warns before they expire */
  settings: SettingField[];
}
