import { faker } from "@faker-js/faker";

import { HttpResponse, http } from "msw";
import type { RequestHandlerOptions } from "msw";

import type {
  SettingAddressField,
  SettingChoiceField,
  SettingCountField,
  SettingDurationField,
  SettingFileField,
  SettingFolderField,
  SettingIPField,
  SettingLimitField,
  SettingListField,
  SettingListenField,
  SettingRateField,
  SettingSizeField,
  SettingSpaceField,
  SettingSwitchField,
  SettingTemplateField,
  SettingWindowField,
  SettingZoneField,
  UpdatesAvailableRow,
  UpdatesCheckFailingLead,
  UpdatesDevelopmentLead,
  UpdatesDevelopmentRow,
  UpdatesDockerControllerLead,
  UpdatesDownloadingRow,
  UpdatesDueTonightLead,
  UpdatesFailedRow,
  UpdatesFinishingJobsRow,
  UpdatesHeldByConversionLead,
  UpdatesHeldByReconcilingLead,
  UpdatesHeldByWaitLead,
  UpdatesManualRow,
  UpdatesNeedsAdminLead,
  UpdatesOffered,
  UpdatesOfflineRow,
  UpdatesOnlyTellMeLead,
  UpdatesPreview,
  UpdatesRestartingRow,
  UpdatesRollbackPreview,
  UpdatesRolledBackAutoLead,
  UpdatesRollingBackLead,
  UpdatesSkippedLead,
  UpdatesSpaceShortLead,
  UpdatesStartupCheckRow,
  UpdatesUnavailable,
  UpdatesUpToDateLead,
  UpdatesUpToDateRow,
  UpdatesUpdateSettings,
  UpdatesUpdatedTodayLead,
  UpdatesUpdatingLead,
  UpdatesView,
} from "../../model";

export const getGetUpdateSettingsResponseSettingDurationFieldMock = (
  overrideResponse: Partial<SettingDurationField> = {},
): SettingDurationField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: faker.number.int(),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    ...(faker.datatype.boolean()
      ? { description: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    ...(faker.datatype.boolean()
      ? { floor: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["duration"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    max: faker.number.int(),
    min: faker.number.int(),
    pendingRestart: faker.datatype.boolean(),
    running: faker.number.int(),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    step: faker.number.int(),
    value: faker.number.int(),
  },
  ...overrideResponse,
});

export const getGetUpdateSettingsResponseSettingCountFieldMock = (
  overrideResponse: Partial<SettingCountField> = {},
): SettingCountField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: faker.number.int(),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    ...(faker.datatype.boolean()
      ? { floor: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["count"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    max: faker.number.int(),
    min: faker.number.int(),
    pendingRestart: faker.datatype.boolean(),
    running: faker.number.int(),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    unit: {
      many: faker.string.alpha({ length: { min: 10, max: 20 } }),
      one: faker.string.alpha({ length: { min: 10, max: 20 } }),
    },
    value: faker.number.int(),
    ...(faker.datatype.boolean()
      ? { zero: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
  },
  ...overrideResponse,
});

export const getGetUpdateSettingsResponseSettingChoiceFieldMock = (
  overrideResponse: Partial<SettingChoiceField> = {},
): SettingChoiceField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["choice"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    options: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
      () => ({
        label: faker.string.alpha({ length: { min: 10, max: 20 } }),
        value: faker.string.alpha({ length: { min: 10, max: 20 } }),
      }),
    ),
    pendingRestart: faker.datatype.boolean(),
    running: faker.string.alpha({ length: { min: 10, max: 20 } }),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdateSettingsResponseSettingWindowFieldMock = (
  overrideResponse: Partial<SettingWindowField> = {},
): SettingWindowField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: {
      end: faker.string.alpha({ length: { min: 10, max: 20 } }),
      start: faker.string.alpha({ length: { min: 10, max: 20 } }),
    },
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["window"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    pendingRestart: faker.datatype.boolean(),
    running: {
      end: faker.string.alpha({ length: { min: 10, max: 20 } }),
      start: faker.string.alpha({ length: { min: 10, max: 20 } }),
    },
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: {
      end: faker.string.alpha({ length: { min: 10, max: 20 } }),
      start: faker.string.alpha({ length: { min: 10, max: 20 } }),
    },
    zone: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdateSettingsResponseSettingListenFieldMock = (
  overrideResponse: Partial<SettingListenField> = {},
): SettingListenField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: {
      address: faker.string.alpha({ length: { min: 10, max: 20 } }),
      host: faker.helpers.arrayElement(["all", "local", "other"] as const),
      port: faker.number.int(),
    },
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["listen"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    pendingRestart: faker.datatype.boolean(),
    running: {
      address: faker.string.alpha({ length: { min: 10, max: 20 } }),
      host: faker.helpers.arrayElement(["all", "local", "other"] as const),
      port: faker.number.int(),
    },
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: {
      address: faker.string.alpha({ length: { min: 10, max: 20 } }),
      host: faker.helpers.arrayElement(["all", "local", "other"] as const),
      port: faker.number.int(),
    },
  },
  ...overrideResponse,
});

export const getGetUpdateSettingsResponseSettingSwitchFieldMock = (
  overrideResponse: Partial<SettingSwitchField> = {},
): SettingSwitchField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: faker.datatype.boolean(),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    ...(faker.datatype.boolean()
      ? { description: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["switch"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    pendingRestart: faker.datatype.boolean(),
    running: faker.datatype.boolean(),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: faker.datatype.boolean(),
  },
  ...overrideResponse,
});

export const getGetUpdateSettingsResponseSettingRateFieldMock = (
  overrideResponse: Partial<SettingRateField> = {},
): SettingRateField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: faker.number.int(),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["rate"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    max: faker.number.int(),
    pendingRestart: faker.datatype.boolean(),
    running: faker.number.int(),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: faker.number.int(),
    ...(faker.datatype.boolean()
      ? { zero: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
  },
  ...overrideResponse,
});

export const getGetUpdateSettingsResponseSettingAddressFieldMock = (
  overrideResponse: Partial<SettingAddressField> = {},
): SettingAddressField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["address"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    pendingRestart: faker.datatype.boolean(),
    running: faker.string.alpha({ length: { min: 10, max: 20 } }),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdateSettingsResponseSettingFolderFieldMock = (
  overrideResponse: Partial<SettingFolderField> = {},
): SettingFolderField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["folder"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    nodeId: faker.string.uuid(),
    pendingRestart: faker.datatype.boolean(),
    purpose: faker.helpers.arrayElement(["downloads", "backups", "converting"] as const),
    running: faker.string.alpha({ length: { min: 10, max: 20 } }),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdateSettingsResponseSettingFileFieldMock = (
  overrideResponse: Partial<SettingFileField> = {},
): SettingFileField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["file"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    nodeId: faker.string.uuid(),
    pendingRestart: faker.datatype.boolean(),
    running: faker.string.alpha({ length: { min: 10, max: 20 } }),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    unsupported: faker.datatype.boolean(),
    value: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdateSettingsResponseSettingSpaceFieldMock = (
  overrideResponse: Partial<SettingSpaceField> = {},
): SettingSpaceField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: {
      amount: faker.number.int({ min: 0 }),
      unit: faker.helpers.arrayElement(["bytes", "percent"] as const),
    },
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["space"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    maxBytes: faker.number.int(),
    pendingRestart: faker.datatype.boolean(),
    running: {
      amount: faker.number.int({ min: 0 }),
      unit: faker.helpers.arrayElement(["bytes", "percent"] as const),
    },
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: {
      amount: faker.number.int({ min: 0 }),
      unit: faker.helpers.arrayElement(["bytes", "percent"] as const),
    },
  },
  ...overrideResponse,
});

export const getGetUpdateSettingsResponseSettingTemplateFieldMock = (
  overrideResponse: Partial<SettingTemplateField> = {},
): SettingTemplateField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    field: faker.string.alpha({ length: { min: 10, max: 20 } }),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["template"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    pendingRestart: faker.datatype.boolean(),
    plain: faker.datatype.boolean(),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdateSettingsResponseSettingListFieldMock = (
  overrideResponse: Partial<SettingListField> = {},
): SettingListField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
      () => faker.string.alpha({ length: { min: 10, max: 20 } }),
    ),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    item: faker.helpers.arrayElement(["extension", "host-port"] as const),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["list"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    min: faker.number.int({ min: 0 }),
    pendingRestart: faker.datatype.boolean(),
    running: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
      () => faker.string.alpha({ length: { min: 10, max: 20 } }),
    ),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
      faker.string.alpha({ length: { min: 10, max: 20 } }),
    ),
  },
  ...overrideResponse,
});

export const getGetUpdateSettingsResponseSettingSizeFieldMock = (
  overrideResponse: Partial<SettingSizeField> = {},
): SettingSizeField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: faker.number.int(),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["size"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    max: faker.number.int(),
    min: faker.number.int(),
    pendingRestart: faker.datatype.boolean(),
    running: faker.number.int(),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: faker.number.int(),
  },
  ...overrideResponse,
});

export const getGetUpdateSettingsResponseSettingIPFieldMock = (
  overrideResponse: Partial<SettingIPField> = {},
): SettingIPField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: faker.helpers.arrayElement([
      faker.string.alpha({ length: { min: 10, max: 20 } }),
      null,
    ]),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    family: faker.helpers.arrayElement(["any", "ipv6"] as const),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["ip"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    pendingRestart: faker.datatype.boolean(),
    running: faker.helpers.arrayElement([
      faker.string.alpha({ length: { min: 10, max: 20 } }),
      null,
    ]),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: faker.helpers.arrayElement([faker.string.alpha({ length: { min: 10, max: 20 } }), null]),
  },
  ...overrideResponse,
});

export const getGetUpdateSettingsResponseSettingLimitFieldMock = (
  overrideResponse: Partial<SettingLimitField> = {},
): SettingLimitField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: {
      count: faker.number.int(),
      ...(faker.datatype.boolean() ? { noLimit: faker.datatype.boolean() } : {}),
    },
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["limit"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    max: faker.number.int(),
    min: faker.number.int(),
    pendingRestart: faker.datatype.boolean(),
    running: {
      count: faker.number.int(),
      ...(faker.datatype.boolean() ? { noLimit: faker.datatype.boolean() } : {}),
    },
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    unit: {
      many: faker.string.alpha({ length: { min: 10, max: 20 } }),
      one: faker.string.alpha({ length: { min: 10, max: 20 } }),
    },
    value: {
      count: faker.number.int(),
      ...(faker.datatype.boolean() ? { noLimit: faker.datatype.boolean() } : {}),
    },
    zero: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdateSettingsResponseSettingZoneFieldMock = (
  overrideResponse: Partial<SettingZoneField> = {},
): SettingZoneField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    clock: faker.string.alpha({ length: { min: 10, max: 20 } }),
    default: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["zone"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    pendingRestart: faker.datatype.boolean(),
    running: faker.string.alpha({ length: { min: 10, max: 20 } }),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdateSettingsResponseMock = (
  overrideResponse: Partial<Extract<UpdatesUpdateSettings, object>> = {},
): UpdatesUpdateSettings => ({
  settings: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.helpers.arrayElement([
      { ...getGetUpdateSettingsResponseSettingDurationFieldMock() },
      { ...getGetUpdateSettingsResponseSettingCountFieldMock() },
      { ...getGetUpdateSettingsResponseSettingChoiceFieldMock() },
      { ...getGetUpdateSettingsResponseSettingWindowFieldMock() },
      { ...getGetUpdateSettingsResponseSettingListenFieldMock() },
      { ...getGetUpdateSettingsResponseSettingSwitchFieldMock() },
      { ...getGetUpdateSettingsResponseSettingRateFieldMock() },
      { ...getGetUpdateSettingsResponseSettingAddressFieldMock() },
      { ...getGetUpdateSettingsResponseSettingFolderFieldMock() },
      { ...getGetUpdateSettingsResponseSettingFileFieldMock() },
      { ...getGetUpdateSettingsResponseSettingSpaceFieldMock() },
      { ...getGetUpdateSettingsResponseSettingTemplateFieldMock() },
      { ...getGetUpdateSettingsResponseSettingListFieldMock() },
      { ...getGetUpdateSettingsResponseSettingSizeFieldMock() },
      { ...getGetUpdateSettingsResponseSettingIPFieldMock() },
      { ...getGetUpdateSettingsResponseSettingLimitFieldMock() },
      { ...getGetUpdateSettingsResponseSettingZoneFieldMock() },
    ]),
  ),
  ...overrideResponse,
});

export const getUpdateUpdateSettingsResponseSettingDurationFieldMock = (
  overrideResponse: Partial<SettingDurationField> = {},
): SettingDurationField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: faker.number.int(),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    ...(faker.datatype.boolean()
      ? { description: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    ...(faker.datatype.boolean()
      ? { floor: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["duration"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    max: faker.number.int(),
    min: faker.number.int(),
    pendingRestart: faker.datatype.boolean(),
    running: faker.number.int(),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    step: faker.number.int(),
    value: faker.number.int(),
  },
  ...overrideResponse,
});

export const getUpdateUpdateSettingsResponseSettingCountFieldMock = (
  overrideResponse: Partial<SettingCountField> = {},
): SettingCountField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: faker.number.int(),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    ...(faker.datatype.boolean()
      ? { floor: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["count"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    max: faker.number.int(),
    min: faker.number.int(),
    pendingRestart: faker.datatype.boolean(),
    running: faker.number.int(),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    unit: {
      many: faker.string.alpha({ length: { min: 10, max: 20 } }),
      one: faker.string.alpha({ length: { min: 10, max: 20 } }),
    },
    value: faker.number.int(),
    ...(faker.datatype.boolean()
      ? { zero: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
  },
  ...overrideResponse,
});

export const getUpdateUpdateSettingsResponseSettingChoiceFieldMock = (
  overrideResponse: Partial<SettingChoiceField> = {},
): SettingChoiceField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["choice"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    options: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
      () => ({
        label: faker.string.alpha({ length: { min: 10, max: 20 } }),
        value: faker.string.alpha({ length: { min: 10, max: 20 } }),
      }),
    ),
    pendingRestart: faker.datatype.boolean(),
    running: faker.string.alpha({ length: { min: 10, max: 20 } }),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getUpdateUpdateSettingsResponseSettingWindowFieldMock = (
  overrideResponse: Partial<SettingWindowField> = {},
): SettingWindowField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: {
      end: faker.string.alpha({ length: { min: 10, max: 20 } }),
      start: faker.string.alpha({ length: { min: 10, max: 20 } }),
    },
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["window"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    pendingRestart: faker.datatype.boolean(),
    running: {
      end: faker.string.alpha({ length: { min: 10, max: 20 } }),
      start: faker.string.alpha({ length: { min: 10, max: 20 } }),
    },
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: {
      end: faker.string.alpha({ length: { min: 10, max: 20 } }),
      start: faker.string.alpha({ length: { min: 10, max: 20 } }),
    },
    zone: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getUpdateUpdateSettingsResponseSettingListenFieldMock = (
  overrideResponse: Partial<SettingListenField> = {},
): SettingListenField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: {
      address: faker.string.alpha({ length: { min: 10, max: 20 } }),
      host: faker.helpers.arrayElement(["all", "local", "other"] as const),
      port: faker.number.int(),
    },
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["listen"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    pendingRestart: faker.datatype.boolean(),
    running: {
      address: faker.string.alpha({ length: { min: 10, max: 20 } }),
      host: faker.helpers.arrayElement(["all", "local", "other"] as const),
      port: faker.number.int(),
    },
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: {
      address: faker.string.alpha({ length: { min: 10, max: 20 } }),
      host: faker.helpers.arrayElement(["all", "local", "other"] as const),
      port: faker.number.int(),
    },
  },
  ...overrideResponse,
});

export const getUpdateUpdateSettingsResponseSettingSwitchFieldMock = (
  overrideResponse: Partial<SettingSwitchField> = {},
): SettingSwitchField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: faker.datatype.boolean(),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    ...(faker.datatype.boolean()
      ? { description: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["switch"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    pendingRestart: faker.datatype.boolean(),
    running: faker.datatype.boolean(),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: faker.datatype.boolean(),
  },
  ...overrideResponse,
});

export const getUpdateUpdateSettingsResponseSettingRateFieldMock = (
  overrideResponse: Partial<SettingRateField> = {},
): SettingRateField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: faker.number.int(),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["rate"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    max: faker.number.int(),
    pendingRestart: faker.datatype.boolean(),
    running: faker.number.int(),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: faker.number.int(),
    ...(faker.datatype.boolean()
      ? { zero: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
  },
  ...overrideResponse,
});

export const getUpdateUpdateSettingsResponseSettingAddressFieldMock = (
  overrideResponse: Partial<SettingAddressField> = {},
): SettingAddressField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["address"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    pendingRestart: faker.datatype.boolean(),
    running: faker.string.alpha({ length: { min: 10, max: 20 } }),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getUpdateUpdateSettingsResponseSettingFolderFieldMock = (
  overrideResponse: Partial<SettingFolderField> = {},
): SettingFolderField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["folder"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    nodeId: faker.string.uuid(),
    pendingRestart: faker.datatype.boolean(),
    purpose: faker.helpers.arrayElement(["downloads", "backups", "converting"] as const),
    running: faker.string.alpha({ length: { min: 10, max: 20 } }),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getUpdateUpdateSettingsResponseSettingFileFieldMock = (
  overrideResponse: Partial<SettingFileField> = {},
): SettingFileField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["file"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    nodeId: faker.string.uuid(),
    pendingRestart: faker.datatype.boolean(),
    running: faker.string.alpha({ length: { min: 10, max: 20 } }),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    unsupported: faker.datatype.boolean(),
    value: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getUpdateUpdateSettingsResponseSettingSpaceFieldMock = (
  overrideResponse: Partial<SettingSpaceField> = {},
): SettingSpaceField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: {
      amount: faker.number.int({ min: 0 }),
      unit: faker.helpers.arrayElement(["bytes", "percent"] as const),
    },
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["space"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    maxBytes: faker.number.int(),
    pendingRestart: faker.datatype.boolean(),
    running: {
      amount: faker.number.int({ min: 0 }),
      unit: faker.helpers.arrayElement(["bytes", "percent"] as const),
    },
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: {
      amount: faker.number.int({ min: 0 }),
      unit: faker.helpers.arrayElement(["bytes", "percent"] as const),
    },
  },
  ...overrideResponse,
});

export const getUpdateUpdateSettingsResponseSettingTemplateFieldMock = (
  overrideResponse: Partial<SettingTemplateField> = {},
): SettingTemplateField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    field: faker.string.alpha({ length: { min: 10, max: 20 } }),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["template"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    pendingRestart: faker.datatype.boolean(),
    plain: faker.datatype.boolean(),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getUpdateUpdateSettingsResponseSettingListFieldMock = (
  overrideResponse: Partial<SettingListField> = {},
): SettingListField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
      () => faker.string.alpha({ length: { min: 10, max: 20 } }),
    ),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    item: faker.helpers.arrayElement(["extension", "host-port"] as const),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["list"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    min: faker.number.int({ min: 0 }),
    pendingRestart: faker.datatype.boolean(),
    running: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
      () => faker.string.alpha({ length: { min: 10, max: 20 } }),
    ),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
      faker.string.alpha({ length: { min: 10, max: 20 } }),
    ),
  },
  ...overrideResponse,
});

export const getUpdateUpdateSettingsResponseSettingSizeFieldMock = (
  overrideResponse: Partial<SettingSizeField> = {},
): SettingSizeField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: faker.number.int(),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["size"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    max: faker.number.int(),
    min: faker.number.int(),
    pendingRestart: faker.datatype.boolean(),
    running: faker.number.int(),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: faker.number.int(),
  },
  ...overrideResponse,
});

export const getUpdateUpdateSettingsResponseSettingIPFieldMock = (
  overrideResponse: Partial<SettingIPField> = {},
): SettingIPField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: faker.helpers.arrayElement([
      faker.string.alpha({ length: { min: 10, max: 20 } }),
      null,
    ]),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    family: faker.helpers.arrayElement(["any", "ipv6"] as const),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["ip"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    pendingRestart: faker.datatype.boolean(),
    running: faker.helpers.arrayElement([
      faker.string.alpha({ length: { min: 10, max: 20 } }),
      null,
    ]),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: faker.helpers.arrayElement([faker.string.alpha({ length: { min: 10, max: 20 } }), null]),
  },
  ...overrideResponse,
});

export const getUpdateUpdateSettingsResponseSettingLimitFieldMock = (
  overrideResponse: Partial<SettingLimitField> = {},
): SettingLimitField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    default: {
      count: faker.number.int(),
      ...(faker.datatype.boolean() ? { noLimit: faker.datatype.boolean() } : {}),
    },
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["limit"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    max: faker.number.int(),
    min: faker.number.int(),
    pendingRestart: faker.datatype.boolean(),
    running: {
      count: faker.number.int(),
      ...(faker.datatype.boolean() ? { noLimit: faker.datatype.boolean() } : {}),
    },
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    unit: {
      many: faker.string.alpha({ length: { min: 10, max: 20 } }),
      one: faker.string.alpha({ length: { min: 10, max: 20 } }),
    },
    value: {
      count: faker.number.int(),
      ...(faker.datatype.boolean() ? { noLimit: faker.datatype.boolean() } : {}),
    },
    zero: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getUpdateUpdateSettingsResponseSettingZoneFieldMock = (
  overrideResponse: Partial<SettingZoneField> = {},
): SettingZoneField => ({
  ...{
    applies: faker.helpers.arrayElement(["live", "restart"] as const),
    clock: faker.string.alpha({ length: { min: 10, max: 20 } }),
    default: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { defaultFrom: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    isDefault: faker.datatype.boolean(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["zone"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { lockedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    pendingRestart: faker.datatype.boolean(),
    running: faker.string.alpha({ length: { min: 10, max: 20 } }),
    source: faker.helpers.arrayElement([
      "database",
      "default",
      "config.yaml",
      ".env",
      "env",
    ] as const),
    value: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getUpdateUpdateSettingsResponseMock = (
  overrideResponse: Partial<Extract<UpdatesUpdateSettings, object>> = {},
): UpdatesUpdateSettings => ({
  settings: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.helpers.arrayElement([
      { ...getUpdateUpdateSettingsResponseSettingDurationFieldMock() },
      { ...getUpdateUpdateSettingsResponseSettingCountFieldMock() },
      { ...getUpdateUpdateSettingsResponseSettingChoiceFieldMock() },
      { ...getUpdateUpdateSettingsResponseSettingWindowFieldMock() },
      { ...getUpdateUpdateSettingsResponseSettingListenFieldMock() },
      { ...getUpdateUpdateSettingsResponseSettingSwitchFieldMock() },
      { ...getUpdateUpdateSettingsResponseSettingRateFieldMock() },
      { ...getUpdateUpdateSettingsResponseSettingAddressFieldMock() },
      { ...getUpdateUpdateSettingsResponseSettingFolderFieldMock() },
      { ...getUpdateUpdateSettingsResponseSettingFileFieldMock() },
      { ...getUpdateUpdateSettingsResponseSettingSpaceFieldMock() },
      { ...getUpdateUpdateSettingsResponseSettingTemplateFieldMock() },
      { ...getUpdateUpdateSettingsResponseSettingListFieldMock() },
      { ...getUpdateUpdateSettingsResponseSettingSizeFieldMock() },
      { ...getUpdateUpdateSettingsResponseSettingIPFieldMock() },
      { ...getUpdateUpdateSettingsResponseSettingLimitFieldMock() },
      { ...getUpdateUpdateSettingsResponseSettingZoneFieldMock() },
    ]),
  ),
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesDevelopmentLeadMock = (
  overrideResponse: Partial<UpdatesDevelopmentLead> = {},
): UpdatesDevelopmentLead => ({
  ...{ state: faker.helpers.arrayElement(["development"] as const) },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesUpdatingLeadMock = (
  overrideResponse: Partial<UpdatesUpdatingLead> = {},
): UpdatesUpdatingLead => ({
  ...{
    node: faker.string.alpha({ length: { min: 10, max: 20 } }),
    others: faker.number.int({ min: 0 }),
    state: faker.helpers.arrayElement(["updating"] as const),
    to: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesRollingBackLeadMock = (
  overrideResponse: Partial<UpdatesRollingBackLead> = {},
): UpdatesRollingBackLead => ({
  ...{
    state: faker.helpers.arrayElement(["rollingBack"] as const),
    to: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesRolledBackAutoLeadMock = (
  overrideResponse: Partial<UpdatesRolledBackAutoLead> = {},
): UpdatesRolledBackAutoLead => ({
  ...{
    back: faker.string.alpha({ length: { min: 10, max: 20 } }),
    failed: faker.string.alpha({ length: { min: 10, max: 20 } }),
    state: faker.helpers.arrayElement(["rolledBackAuto"] as const),
  },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesNeedsAdminLeadMock = (
  overrideResponse: Partial<UpdatesNeedsAdminLead> = {},
): UpdatesNeedsAdminLead => ({
  ...{
    node: faker.string.alpha({ length: { min: 10, max: 20 } }),
    pull: faker.string.alpha({ length: { min: 10, max: 20 } }),
    state: faker.helpers.arrayElement(["needsAdmin"] as const),
    version: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesDockerControllerLeadMock = (
  overrideResponse: Partial<UpdatesDockerControllerLead> = {},
): UpdatesDockerControllerLead => ({
  ...{
    pull: faker.string.alpha({ length: { min: 10, max: 20 } }),
    state: faker.helpers.arrayElement(["dockerController"] as const),
    version: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesSpaceShortLeadMock = (
  overrideResponse: Partial<UpdatesSpaceShortLead> = {},
): UpdatesSpaceShortLead => ({
  ...{
    bytes: faker.number.int({ min: 1 }),
    next: faker.date.past().toISOString().slice(0, 19) + "Z",
    state: faker.helpers.arrayElement(["spaceShort"] as const),
    version: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesHeldByReconcilingLeadMock = (
  overrideResponse: Partial<UpdatesHeldByReconcilingLead> = {},
): UpdatesHeldByReconcilingLead => ({
  ...{
    state: faker.helpers.arrayElement(["heldByReconciling"] as const),
    version: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesHeldByConversionLeadMock = (
  overrideResponse: Partial<UpdatesHeldByConversionLead> = {},
): UpdatesHeldByConversionLead => ({
  ...{
    next: faker.date.past().toISOString().slice(0, 19) + "Z",
    node: faker.string.alpha({ length: { min: 10, max: 20 } }),
    state: faker.helpers.arrayElement(["heldByConversion"] as const),
    version: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesHeldByWaitLeadMock = (
  overrideResponse: Partial<UpdatesHeldByWaitLead> = {},
): UpdatesHeldByWaitLead => ({
  ...{
    installsAt: faker.date.past().toISOString().slice(0, 19) + "Z",
    state: faker.helpers.arrayElement(["heldByWait"] as const),
    version: faker.string.alpha({ length: { min: 10, max: 20 } }),
    waitSeconds: faker.number.int({ min: 0 }),
  },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesDueTonightLeadMock = (
  overrideResponse: Partial<UpdatesDueTonightLead> = {},
): UpdatesDueTonightLead => ({
  ...{
    at: faker.date.past().toISOString().slice(0, 19) + "Z",
    state: faker.helpers.arrayElement(["dueTonight"] as const),
    version: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesSkippedLeadMock = (
  overrideResponse: Partial<UpdatesSkippedLead> = {},
): UpdatesSkippedLead => ({
  ...{
    state: faker.helpers.arrayElement(["skipped"] as const),
    version: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesOnlyTellMeLeadMock = (
  overrideResponse: Partial<UpdatesOnlyTellMeLead> = {},
): UpdatesOnlyTellMeLead => ({
  ...{
    state: faker.helpers.arrayElement(["onlyTellMe"] as const),
    version: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesUpdatedTodayLeadMock = (
  overrideResponse: Partial<UpdatesUpdatedTodayLead> = {},
): UpdatesUpdatedTodayLead => ({
  ...{
    at: faker.date.past().toISOString().slice(0, 19) + "Z",
    back: faker.helpers.arrayElement([faker.string.alpha({ length: { min: 10, max: 20 } }), null]),
    state: faker.helpers.arrayElement(["updatedToday"] as const),
    to: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesCheckFailingLeadMock = (
  overrideResponse: Partial<UpdatesCheckFailingLead> = {},
): UpdatesCheckFailingLead => ({
  ...{
    nodes: faker.number.int({ min: 1 }),
    since: faker.date.past().toISOString().slice(0, 19) + "Z",
    state: faker.helpers.arrayElement(["checkFailing"] as const),
    version: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesUpToDateLeadMock = (
  overrideResponse: Partial<UpdatesUpToDateLead> = {},
): UpdatesUpToDateLead => ({
  ...{
    nodes: faker.number.int({ min: 1 }),
    state: faker.helpers.arrayElement(["upToDate"] as const),
    version: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesUpToDateRowMock = (
  overrideResponse: Partial<UpdatesUpToDateRow> = {},
): UpdatesUpToDateRow => ({
  ...{ state: faker.helpers.arrayElement(["upToDate"] as const) },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesAvailableRowMock = (
  overrideResponse: Partial<UpdatesAvailableRow> = {},
): UpdatesAvailableRow => ({
  ...{
    state: faker.helpers.arrayElement(["available"] as const),
    version: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesDownloadingRowMock = (
  overrideResponse: Partial<UpdatesDownloadingRow> = {},
): UpdatesDownloadingRow => ({
  ...{
    forNode: faker.datatype.boolean(),
    percent: faker.number.int({ min: 0, max: 100 }),
    state: faker.helpers.arrayElement(["downloading"] as const),
    version: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesFinishingJobsRowMock = (
  overrideResponse: Partial<UpdatesFinishingJobsRow> = {},
): UpdatesFinishingJobsRow => ({
  ...{
    jobs: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
      () => ({
        kind: faker.helpers.arrayElement([
          "search",
          "import",
          "move",
          "transfer",
          "conversion",
          "subtitle-search",
          "task",
          "intake",
        ] as const),
        label: faker.string.alpha({ length: { min: 10, max: 20 } }),
        node: faker.string.alpha({ length: { min: 10, max: 20 } }),
      }),
    ),
    state: faker.helpers.arrayElement(["finishingJobs"] as const),
  },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesRestartingRowMock = (
  overrideResponse: Partial<UpdatesRestartingRow> = {},
): UpdatesRestartingRow => ({
  ...{ state: faker.helpers.arrayElement(["restarting"] as const) },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesStartupCheckRowMock = (
  overrideResponse: Partial<UpdatesStartupCheckRow> = {},
): UpdatesStartupCheckRow => ({
  ...{ state: faker.helpers.arrayElement(["startupCheck"] as const) },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesFailedRowMock = (
  overrideResponse: Partial<UpdatesFailedRow> = {},
): UpdatesFailedRow => ({
  ...{
    failure: faker.helpers.arrayElement([
      "noSpace",
      "downloadFailed",
      "verifyFailed",
      "swapFailed",
      "trialFailed",
    ] as const),
    state: faker.helpers.arrayElement(["failed"] as const),
    version: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesManualRowMock = (
  overrideResponse: Partial<UpdatesManualRow> = {},
): UpdatesManualRow => ({
  ...{
    pull: faker.string.alpha({ length: { min: 10, max: 20 } }),
    state: faker.helpers.arrayElement(["manual"] as const),
  },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesOfflineRowMock = (
  overrideResponse: Partial<UpdatesOfflineRow> = {},
): UpdatesOfflineRow => ({
  ...{ state: faker.helpers.arrayElement(["offline"] as const) },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesDevelopmentRowMock = (
  overrideResponse: Partial<UpdatesDevelopmentRow> = {},
): UpdatesDevelopmentRow => ({
  ...{ state: faker.helpers.arrayElement(["development"] as const) },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesOfferedMock = (
  overrideResponse: Partial<UpdatesOffered> = {},
): UpdatesOffered => ({
  ...{
    state: faker.helpers.arrayElement(["offered"] as const),
    version: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetUpdatesResponseUpdatesUnavailableMock = (
  overrideResponse: Partial<UpdatesUnavailable> = {},
): UpdatesUnavailable => ({
  ...{
    reason: faker.helpers.arrayElement([
      "noPrevious",
      "backupDeleted",
      "filesMissing",
      "docker",
      "development",
      "controllerChanged",
    ] as const),
    state: faker.helpers.arrayElement(["unavailable"] as const),
  },
  ...overrideResponse,
});

export const getGetUpdatesResponseMock = (
  overrideResponse: Partial<Extract<UpdatesView, object>> = {},
): UpdatesView => ({
  actions: faker.helpers.arrayElements(["check", "install", "cancel", "rollBack"] as const),
  candidate: faker.helpers.arrayElement([
    {
      beta: faker.datatype.boolean(),
      published: faker.date.past().toISOString().slice(0, 19) + "Z",
      skipped: faker.datatype.boolean(),
      version: faker.string.alpha({ length: { min: 10, max: 20 } }),
    },
    null,
  ]),
  current: faker.helpers.arrayElement([faker.string.alpha({ length: { min: 10, max: 20 } }), null]),
  details: {
    checkResult: faker.helpers.arrayElement(["ok", "failing", "limited"] as const),
    keyId: faker.helpers.arrayElement([faker.string.alpha({ length: { min: 10, max: 20 } }), null]),
    lastCheck: faker.helpers.arrayElement([
      faker.date.past().toISOString().slice(0, 19) + "Z",
      null,
    ]),
  },
  lead: faker.helpers.arrayElement([
    { ...getGetUpdatesResponseUpdatesDevelopmentLeadMock() },
    { ...getGetUpdatesResponseUpdatesUpdatingLeadMock() },
    { ...getGetUpdatesResponseUpdatesRollingBackLeadMock() },
    { ...getGetUpdatesResponseUpdatesRolledBackAutoLeadMock() },
    { ...getGetUpdatesResponseUpdatesNeedsAdminLeadMock() },
    { ...getGetUpdatesResponseUpdatesDockerControllerLeadMock() },
    { ...getGetUpdatesResponseUpdatesSpaceShortLeadMock() },
    { ...getGetUpdatesResponseUpdatesHeldByReconcilingLeadMock() },
    { ...getGetUpdatesResponseUpdatesHeldByConversionLeadMock() },
    { ...getGetUpdatesResponseUpdatesHeldByWaitLeadMock() },
    { ...getGetUpdatesResponseUpdatesDueTonightLeadMock() },
    { ...getGetUpdatesResponseUpdatesSkippedLeadMock() },
    { ...getGetUpdatesResponseUpdatesOnlyTellMeLeadMock() },
    { ...getGetUpdatesResponseUpdatesUpdatedTodayLeadMock() },
    { ...getGetUpdatesResponseUpdatesCheckFailingLeadMock() },
    { ...getGetUpdatesResponseUpdatesUpToDateLeadMock() },
  ]),
  nodes: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    ...(faker.datatype.boolean()
      ? { arch: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    id: faker.string.uuid(),
    ...(faker.datatype.boolean()
      ? {
          install: faker.helpers.arrayElement([
            "dev",
            "msi",
            "zip",
            "app",
            "deb",
            "rpm",
            "appimage",
            "tarball",
            "docker",
          ] as const),
        }
      : {}),
    name: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? { os: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    row: faker.helpers.arrayElement([
      { ...getGetUpdatesResponseUpdatesUpToDateRowMock() },
      { ...getGetUpdatesResponseUpdatesAvailableRowMock() },
      { ...getGetUpdatesResponseUpdatesDownloadingRowMock() },
      { ...getGetUpdatesResponseUpdatesFinishingJobsRowMock() },
      { ...getGetUpdatesResponseUpdatesRestartingRowMock() },
      { ...getGetUpdatesResponseUpdatesStartupCheckRowMock() },
      { ...getGetUpdatesResponseUpdatesFailedRowMock() },
      { ...getGetUpdatesResponseUpdatesManualRowMock() },
      { ...getGetUpdatesResponseUpdatesOfflineRowMock() },
      { ...getGetUpdatesResponseUpdatesDevelopmentRowMock() },
    ]),
    version: faker.helpers.arrayElement([
      faker.string.alpha({ length: { min: 10, max: 20 } }),
      null,
    ]),
  })),
  rollback: faker.helpers.arrayElement([
    { ...getGetUpdatesResponseUpdatesOfferedMock() },
    { ...getGetUpdatesResponseUpdatesUnavailableMock() },
  ]),
  run: faker.helpers.arrayElement([
    {
      cause: faker.helpers.arrayElement(["window", "now", "rollback"] as const),
      from: faker.string.alpha({ length: { min: 10, max: 20 } }),
      steps: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          at: faker.date.past().toISOString().slice(0, 19) + "Z",
          step: faker.helpers.arrayElement([
            "preflight",
            "download",
            "finishingJobs",
            "restart",
            "startupCheck",
            "passed",
          ] as const),
        }),
      ),
      to: faker.string.alpha({ length: { min: 10, max: 20 } }),
    },
    null,
  ]),
  whatsNew: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      notes: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          kind: faker.helpers.arrayElement(["heading", "paragraph", "item"] as const),
          level: faker.number.int({ min: 0, max: 3 }),
          spans: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
            () => ({
              ...(faker.datatype.boolean()
                ? { href: faker.string.alpha({ length: { min: 10, max: 20 } }) }
                : {}),
              kind: faker.helpers.arrayElement(["text", "code", "link"] as const),
              text: faker.string.alpha({ length: { min: 10, max: 20 } }),
            }),
          ),
        }),
      ),
      published: faker.date.past().toISOString().slice(0, 19) + "Z",
      version: faker.string.alpha({ length: { min: 10, max: 20 } }),
    }),
  ),
  ...overrideResponse,
});

export const getPreviewUpdateResponseMock = (
  overrideResponse: Partial<Extract<UpdatesPreview, object>> = {},
): UpdatesPreview => ({
  dockerWorkers: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      name: faker.string.alpha({ length: { min: 10, max: 20 } }),
      pull: faker.string.alpha({ length: { min: 10, max: 20 } }),
    }),
  ),
  stops: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    kind: faker.helpers.arrayElement([
      "search",
      "import",
      "move",
      "transfer",
      "conversion",
      "subtitle-search",
      "task",
      "intake",
    ] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    node: faker.string.alpha({ length: { min: 10, max: 20 } }),
  })),
  streams: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      node: faker.string.alpha({ length: { min: 10, max: 20 } }),
      playing: faker.number.int({ min: 1 }),
    }),
  ),
  version: faker.string.alpha({ length: { min: 10, max: 20 } }),
  ...overrideResponse,
});

export const getPreviewRollbackResponseMock = (
  overrideResponse: Partial<Extract<UpdatesRollbackPreview, object>> = {},
): UpdatesRollbackPreview => ({
  backup: {
    name: faker.string.alpha({ length: { min: 10, max: 20 } }),
    takenAt: faker.date.past().toISOString().slice(0, 19) + "Z",
  },
  dockerWorkers: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      name: faker.string.alpha({ length: { min: 10, max: 20 } }),
      pull: faker.string.alpha({ length: { min: 10, max: 20 } }),
    }),
  ),
  lost: { grabs: faker.number.int({ min: 0 }), imports: faker.number.int({ min: 0 }) },
  version: faker.string.alpha({ length: { min: 10, max: 20 } }),
  ...overrideResponse,
});

export const getGetUpdateSettingsMockHandler = (
  overrideResponse?:
    | UpdatesUpdateSettings
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<UpdatesUpdateSettings> | UpdatesUpdateSettings),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/update-settings",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getGetUpdateSettingsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getUpdateUpdateSettingsMockHandler = (
  overrideResponse?:
    | UpdatesUpdateSettings
    | ((
        info: Parameters<Parameters<typeof http.patch>[1]>[0],
      ) => Promise<UpdatesUpdateSettings> | UpdatesUpdateSettings),
  options?: RequestHandlerOptions,
) => {
  return http.patch(
    "*/api/v1/update-settings",
    async (info: Parameters<Parameters<typeof http.patch>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getUpdateUpdateSettingsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getGetUpdatesMockHandler = (
  overrideResponse?:
    | UpdatesView
    | ((info: Parameters<Parameters<typeof http.get>[1]>[0]) => Promise<UpdatesView> | UpdatesView),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/updates",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getGetUpdatesResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getCancelUpdateMockHandler = (
  overrideResponse?:
    | void
    | ((info: Parameters<Parameters<typeof http.post>[1]>[0]) => Promise<void> | void),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/updates/cancel",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      if (typeof overrideResponse === "function") {
        await overrideResponse(info);
      }

      return new HttpResponse(null, { status: 204 });
    },
    options,
  );
};

export const getCheckForUpdatesMockHandler = (
  overrideResponse?:
    | void
    | ((info: Parameters<Parameters<typeof http.post>[1]>[0]) => Promise<void> | void),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/updates/check",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      if (typeof overrideResponse === "function") {
        await overrideResponse(info);
      }

      return new HttpResponse(null, { status: 202 });
    },
    options,
  );
};

export const getInstallUpdateMockHandler = (
  overrideResponse?:
    | void
    | ((info: Parameters<Parameters<typeof http.post>[1]>[0]) => Promise<void> | void),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/updates/install",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      if (typeof overrideResponse === "function") {
        await overrideResponse(info);
      }

      return new HttpResponse(null, { status: 202 });
    },
    options,
  );
};

export const getPreviewUpdateMockHandler = (
  overrideResponse?:
    | UpdatesPreview
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<UpdatesPreview> | UpdatesPreview),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/updates/install/preview",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getPreviewUpdateResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getRetryNodeUpdateMockHandler = (
  overrideResponse?:
    | void
    | ((info: Parameters<Parameters<typeof http.post>[1]>[0]) => Promise<void> | void),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/updates/nodes/:node/retry",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      if (typeof overrideResponse === "function") {
        await overrideResponse(info);
      }

      return new HttpResponse(null, { status: 204 });
    },
    options,
  );
};

export const getRollBackMockHandler = (
  overrideResponse?:
    | void
    | ((info: Parameters<Parameters<typeof http.post>[1]>[0]) => Promise<void> | void),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/updates/rollback",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      if (typeof overrideResponse === "function") {
        await overrideResponse(info);
      }

      return new HttpResponse(null, { status: 202 });
    },
    options,
  );
};

export const getPreviewRollbackMockHandler = (
  overrideResponse?:
    | UpdatesRollbackPreview
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<UpdatesRollbackPreview> | UpdatesRollbackPreview),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/updates/rollback/preview",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getPreviewRollbackResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};
export const getUpdatesMock = () => [
  getGetUpdateSettingsMockHandler(),
  getUpdateUpdateSettingsMockHandler(),
  getGetUpdatesMockHandler(),
  getCancelUpdateMockHandler(),
  getCheckForUpdatesMockHandler(),
  getInstallUpdateMockHandler(),
  getPreviewUpdateMockHandler(),
  getRetryNodeUpdateMockHandler(),
  getRollBackMockHandler(),
  getPreviewRollbackMockHandler(),
];
