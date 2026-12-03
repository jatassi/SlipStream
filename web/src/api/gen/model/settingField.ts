import type { SettingAddressField } from "./settingAddressField.ts";
import type { SettingChoiceField } from "./settingChoiceField.ts";
import type { SettingCountField } from "./settingCountField.ts";
import type { SettingDurationField } from "./settingDurationField.ts";
import type { SettingFileField } from "./settingFileField.ts";
import type { SettingFolderField } from "./settingFolderField.ts";
import type { SettingIPField } from "./settingIPField.ts";
import type { SettingLimitField } from "./settingLimitField.ts";
import type { SettingListenField } from "./settingListenField.ts";
import type { SettingListField } from "./settingListField.ts";
import type { SettingRateField } from "./settingRateField.ts";
import type { SettingSizeField } from "./settingSizeField.ts";
import type { SettingSpaceField } from "./settingSpaceField.ts";
import type { SettingSwitchField } from "./settingSwitchField.ts";
import type { SettingTemplateField } from "./settingTemplateField.ts";
import type { SettingWindowField } from "./settingWindowField.ts";
import type { SettingZoneField } from "./settingZoneField.ts";

export type SettingField =
  | SettingDurationField
  | SettingCountField
  | SettingChoiceField
  | SettingWindowField
  | SettingListenField
  | SettingSwitchField
  | SettingRateField
  | SettingAddressField
  | SettingFolderField
  | SettingFileField
  | SettingSpaceField
  | SettingTemplateField
  | SettingListField
  | SettingSizeField
  | SettingIPField
  | SettingLimitField
  | SettingZoneField;
