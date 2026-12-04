import type { SettingLimitFieldApplies } from "./settingLimitFieldApplies.ts";
import type { SettingLimitFieldKind } from "./settingLimitFieldKind.ts";
import type { SettingLimitFieldSource } from "./settingLimitFieldSource.ts";
import type { SettingLimitValue } from "./settingLimitValue.ts";
import type { SettingNoun } from "./settingNoun.ts";

export interface SettingLimitField {
  applies: SettingLimitFieldApplies;
  default: SettingLimitValue;
  /** Where the default comes from, when it is another setting's value */
  defaultFrom?: string;
  /** The setting has no override; Reset to default leaves it unchanged */
  isDefault: boolean;
  key: string;
  kind: SettingLimitFieldKind;
  label: string;
  /** The environment variable that sets the value; the control is read-only */
  lockedBy?: string;
  max: number;
  min: number;
  /** The saved value differs from the running one until the Node restarts */
  pendingRestart: boolean;
  running: SettingLimitValue;
  source: SettingLimitFieldSource;
  unit: SettingNoun;
  value: SettingLimitValue;
  /** The words for 0, such as Approve each one myself */
  zero: string;
}
