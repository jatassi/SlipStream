import type { SettingZoneFieldApplies } from "./settingZoneFieldApplies.ts";
import type { SettingZoneFieldKind } from "./settingZoneFieldKind.ts";
import type { SettingZoneFieldSource } from "./settingZoneFieldSource.ts";

export interface SettingZoneField {
  applies: SettingZoneFieldApplies;
  /** The abbreviation of the Controller's clock's time zone, such as UTC */
  clock: string;
  default: string;
  /** Where the default comes from, when it is another setting's value */
  defaultFrom?: string;
  /** The setting has no override; Reset to default leaves it unchanged */
  isDefault: boolean;
  key: string;
  kind: SettingZoneFieldKind;
  label: string;
  /** The environment variable that sets the value; the control is read-only */
  lockedBy?: string;
  /** The saved value differs from the running one until the Node restarts */
  pendingRestart: boolean;
  running: string;
  source: SettingZoneFieldSource;
  /** The time zone's name, such as Europe/London; empty uses the Controller's clock */
  value: string;
}
