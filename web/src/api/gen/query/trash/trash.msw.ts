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
  TrashCheckStarted,
  TrashChosen,
  TrashFileNamesSet,
  TrashFirstRunSaved,
  TrashQualityProfiles,
  TrashReviewList,
  TrashStatus,
  TrashTargetAdded,
  TrashTrackingList,
} from "../../model";

export const getGetTrashGuidesResponseSettingDurationFieldMock = (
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

export const getGetTrashGuidesResponseSettingCountFieldMock = (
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

export const getGetTrashGuidesResponseSettingChoiceFieldMock = (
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

export const getGetTrashGuidesResponseSettingWindowFieldMock = (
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

export const getGetTrashGuidesResponseSettingListenFieldMock = (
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

export const getGetTrashGuidesResponseSettingSwitchFieldMock = (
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

export const getGetTrashGuidesResponseSettingRateFieldMock = (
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

export const getGetTrashGuidesResponseSettingAddressFieldMock = (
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

export const getGetTrashGuidesResponseSettingFolderFieldMock = (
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

export const getGetTrashGuidesResponseSettingFileFieldMock = (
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

export const getGetTrashGuidesResponseSettingSpaceFieldMock = (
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

export const getGetTrashGuidesResponseSettingTemplateFieldMock = (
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

export const getGetTrashGuidesResponseSettingListFieldMock = (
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

export const getGetTrashGuidesResponseSettingSizeFieldMock = (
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

export const getGetTrashGuidesResponseSettingIPFieldMock = (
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

export const getGetTrashGuidesResponseSettingLimitFieldMock = (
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

export const getGetTrashGuidesResponseSettingZoneFieldMock = (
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

export const getGetTrashGuidesResponseMock = (
  overrideResponse: Partial<Extract<TrashStatus, object>> = {},
): TrashStatus => ({
  apps: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    app: faker.helpers.arrayElement(["radarr", "sonarr"] as const),
    contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
  })),
  behind: faker.datatype.boolean(),
  changedHere: faker.number.int({ min: 0 }),
  checkedAt: faker.helpers.arrayElement([faker.date.past().toISOString().slice(0, 19) + "Z", null]),
  commit: faker.string.alpha({ length: { min: 10, max: 20 } }),
  date: faker.helpers.arrayElement([faker.date.past().toISOString().slice(0, 19) + "Z", null]),
  failure: faker.helpers.arrayElement([faker.string.alpha({ length: { min: 10, max: 20 } }), null]),
  missing: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  newChoices: faker.number.int({ min: 0 }),
  reviews: faker.number.int({ min: 0 }),
  settings: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.helpers.arrayElement([
      { ...getGetTrashGuidesResponseSettingDurationFieldMock() },
      { ...getGetTrashGuidesResponseSettingCountFieldMock() },
      { ...getGetTrashGuidesResponseSettingChoiceFieldMock() },
      { ...getGetTrashGuidesResponseSettingWindowFieldMock() },
      { ...getGetTrashGuidesResponseSettingListenFieldMock() },
      { ...getGetTrashGuidesResponseSettingSwitchFieldMock() },
      { ...getGetTrashGuidesResponseSettingRateFieldMock() },
      { ...getGetTrashGuidesResponseSettingAddressFieldMock() },
      { ...getGetTrashGuidesResponseSettingFolderFieldMock() },
      { ...getGetTrashGuidesResponseSettingFileFieldMock() },
      { ...getGetTrashGuidesResponseSettingSpaceFieldMock() },
      { ...getGetTrashGuidesResponseSettingTemplateFieldMock() },
      { ...getGetTrashGuidesResponseSettingListFieldMock() },
      { ...getGetTrashGuidesResponseSettingSizeFieldMock() },
      { ...getGetTrashGuidesResponseSettingIPFieldMock() },
      { ...getGetTrashGuidesResponseSettingLimitFieldMock() },
      { ...getGetTrashGuidesResponseSettingZoneFieldMock() },
    ]),
  ),
  tracked: {
    fileNames: faker.number.int({ min: 0 }),
    formats: faker.number.int({ min: 0 }),
    targets: faker.number.int({ min: 0 }),
  },
  ...overrideResponse,
});

export const getCheckTrashGuidesResponseMock = (
  overrideResponse: Partial<Extract<TrashCheckStarted, object>> = {},
): TrashCheckStarted => ({ runId: faker.number.int(), ...overrideResponse });

export const getSetTrashFileNamesResponseMock = (
  overrideResponse: Partial<Extract<TrashFileNamesSet, object>> = {},
): TrashFileNamesSet => ({
  fileNames: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      field: faker.string.alpha({ length: { min: 10, max: 20 } }),
      template: faker.string.alpha({ length: { min: 10, max: 20 } }),
    }),
  ),
  impact: {
    adjust: {
      bytes: faker.number.int(),
      lost: faker.number.int({ min: 0 }),
      nodes: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => faker.string.alpha({ length: { min: 10, max: 20 } }),
      ),
      seconds: faker.number.int({ min: 0 }),
      works: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          adds: faker.helpers.arrayElements(["stereo", "ac3"] as const),
          bytes: faker.number.int(),
          drops: {
            commentary: faker.number.int({ min: 0 }),
            languages: Array.from(
              { length: faker.number.int({ min: 1, max: 10 }) },
              (_, i) => i + 1,
            ).map(() => faker.string.alpha({ length: { min: 10, max: 20 } })),
          },
          lost: faker.datatype.boolean(),
          seconds: faker.number.int({ min: 0 }),
          title: faker.string.alpha({ length: { min: 10, max: 20 } }),
          workId: faker.string.uuid(),
        }),
      ),
    },
    downloading: faker.number.int({ min: 0 }),
    made: {
      bytes: faker.number.int({ min: 0 }),
      files: faker.number.int({ min: 0 }),
      matching: faker.number.int({ min: 0 }),
      nodes: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => faker.string.alpha({ length: { min: 10, max: 20 } }),
      ),
      rows: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          addedAt: faker.date.past().toISOString().slice(0, 19) + "Z",
          bytes: faker.number.int({ min: 0 }),
          files: faker.number.int({ min: 0 }),
          requested: faker.datatype.boolean(),
          seconds: faker.number.int({ min: 0 }),
          title: faker.string.alpha({ length: { min: 10, max: 20 } }),
          workId: faker.string.uuid(),
        }),
      ),
      seconds: faker.number.int({ min: 0 }),
      unconvertible: Array.from(
        { length: faker.number.int({ min: 1, max: 10 }) },
        (_, i) => i + 1,
      ).map(() => faker.string.uuid()),
      works: faker.number.int({ min: 0 }),
    },
    newlyWanted: faker.number.int({ min: 0 }),
    ownList: faker.number.int({ min: 0 }),
    remake: {
      older: faker.number.int({ min: 0 }),
      rows: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          addedAt: faker.date.past().toISOString().slice(0, 19) + "Z",
          bytes: faker.number.int({ min: 0 }),
          files: faker.number.int({ min: 0 }),
          requested: faker.datatype.boolean(),
          seconds: faker.number.int({ min: 0 }),
          title: faker.string.alpha({ length: { min: 10, max: 20 } }),
          workId: faker.string.uuid(),
        }),
      ),
    },
    renamed: faker.number.int({ min: 0 }),
    renames: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
      () => ({
        files: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
          () => ({
            fileId: faker.string.uuid(),
            from: faker.string.alpha({ length: { min: 10, max: 20 } }),
            to: faker.string.alpha({ length: { min: 10, max: 20 } }),
          }),
        ),
        title: faker.string.alpha({ length: { min: 10, max: 20 } }),
        workId: faker.string.uuid(),
      }),
    ),
    subtitles: {
      days: faker.number.int({ min: 0 }),
      dropped: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          deleted: faker.number.int({ min: 0 }),
          forced: faker.datatype.boolean(),
          language: faker.string.alpha({ length: { min: 10, max: 20 } }),
        }),
      ),
      gained: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          forced: faker.datatype.boolean(),
          language: faker.string.alpha({ length: { min: 10, max: 20 } }),
          needScan: faker.number.int({ min: 0 }),
          searches: faker.number.int({ min: 0 }),
        }),
      ),
    },
    unwanted: { bytes: faker.number.int({ min: 0 }), files: faker.number.int({ min: 0 }) },
    works: faker.number.int({ min: 0 }),
  },
  ...overrideResponse,
});

export const getSaveTrashFirstRunResponseMock = (
  overrideResponse: Partial<Extract<TrashFirstRunSaved, object>> = {},
): TrashFirstRunSaved => ({
  impact: {
    adjust: {
      bytes: faker.number.int(),
      lost: faker.number.int({ min: 0 }),
      nodes: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => faker.string.alpha({ length: { min: 10, max: 20 } }),
      ),
      seconds: faker.number.int({ min: 0 }),
      works: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          adds: faker.helpers.arrayElements(["stereo", "ac3"] as const),
          bytes: faker.number.int(),
          drops: {
            commentary: faker.number.int({ min: 0 }),
            languages: Array.from(
              { length: faker.number.int({ min: 1, max: 10 }) },
              (_, i) => i + 1,
            ).map(() => faker.string.alpha({ length: { min: 10, max: 20 } })),
          },
          lost: faker.datatype.boolean(),
          seconds: faker.number.int({ min: 0 }),
          title: faker.string.alpha({ length: { min: 10, max: 20 } }),
          workId: faker.string.uuid(),
        }),
      ),
    },
    downloading: faker.number.int({ min: 0 }),
    made: {
      bytes: faker.number.int({ min: 0 }),
      files: faker.number.int({ min: 0 }),
      matching: faker.number.int({ min: 0 }),
      nodes: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => faker.string.alpha({ length: { min: 10, max: 20 } }),
      ),
      rows: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          addedAt: faker.date.past().toISOString().slice(0, 19) + "Z",
          bytes: faker.number.int({ min: 0 }),
          files: faker.number.int({ min: 0 }),
          requested: faker.datatype.boolean(),
          seconds: faker.number.int({ min: 0 }),
          title: faker.string.alpha({ length: { min: 10, max: 20 } }),
          workId: faker.string.uuid(),
        }),
      ),
      seconds: faker.number.int({ min: 0 }),
      unconvertible: Array.from(
        { length: faker.number.int({ min: 1, max: 10 }) },
        (_, i) => i + 1,
      ).map(() => faker.string.uuid()),
      works: faker.number.int({ min: 0 }),
    },
    newlyWanted: faker.number.int({ min: 0 }),
    ownList: faker.number.int({ min: 0 }),
    remake: {
      older: faker.number.int({ min: 0 }),
      rows: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          addedAt: faker.date.past().toISOString().slice(0, 19) + "Z",
          bytes: faker.number.int({ min: 0 }),
          files: faker.number.int({ min: 0 }),
          requested: faker.datatype.boolean(),
          seconds: faker.number.int({ min: 0 }),
          title: faker.string.alpha({ length: { min: 10, max: 20 } }),
          workId: faker.string.uuid(),
        }),
      ),
    },
    renamed: faker.number.int({ min: 0 }),
    renames: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
      () => ({
        files: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
          () => ({
            fileId: faker.string.uuid(),
            from: faker.string.alpha({ length: { min: 10, max: 20 } }),
            to: faker.string.alpha({ length: { min: 10, max: 20 } }),
          }),
        ),
        title: faker.string.alpha({ length: { min: 10, max: 20 } }),
        workId: faker.string.uuid(),
      }),
    ),
    subtitles: {
      days: faker.number.int({ min: 0 }),
      dropped: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          deleted: faker.number.int({ min: 0 }),
          forced: faker.datatype.boolean(),
          language: faker.string.alpha({ length: { min: 10, max: 20 } }),
        }),
      ),
      gained: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          forced: faker.datatype.boolean(),
          language: faker.string.alpha({ length: { min: 10, max: 20 } }),
          needScan: faker.number.int({ min: 0 }),
          searches: faker.number.int({ min: 0 }),
        }),
      ),
    },
    unwanted: { bytes: faker.number.int({ min: 0 }), files: faker.number.int({ min: 0 }) },
    works: faker.number.int({ min: 0 }),
  },
  targets: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({ id: faker.string.uuid(), name: faker.string.alpha({ length: { min: 10, max: 20 } }) }),
  ),
  ...overrideResponse,
});

export const getListTrashQualityProfilesResponseMock = (
  overrideResponse: Partial<Extract<TrashQualityProfiles, object>> = {},
): TrashQualityProfiles => ({
  commit: faker.string.alpha({ length: { min: 10, max: 20 } }),
  date: faker.date.past().toISOString().slice(0, 19) + "Z",
  groups: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      group: faker.string.alpha({ length: { min: 10, max: 20 } }),
      qualityProfiles: Array.from(
        { length: faker.number.int({ min: 1, max: 10 }) },
        (_, i) => i + 1,
      ).map(() => ({
        cutoff: faker.string.alpha({ length: { min: 10, max: 20 } }),
        formats: faker.number.int({ min: 0 }),
        groups: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
          () => ({
            default: faker.datatype.boolean(),
            formats: Array.from(
              { length: faker.number.int({ min: 1, max: 10 }) },
              (_, i) => i + 1,
            ).map(() => ({
              default: faker.datatype.boolean(),
              name: faker.string.alpha({ length: { min: 10, max: 20 } }),
              required: faker.datatype.boolean(),
              trashId: faker.string.alpha({ length: { min: 10, max: 20 } }),
            })),
            name: faker.string.alpha({ length: { min: 10, max: 20 } }),
            trashId: faker.string.alpha({ length: { min: 10, max: 20 } }),
          }),
        ),
        leftOut: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
          () => faker.string.alpha({ length: { min: 10, max: 20 } }),
        ),
        name: faker.string.alpha({ length: { min: 10, max: 20 } }),
        recommended: faker.datatype.boolean(),
        scoreSet: faker.string.alpha({ length: { min: 10, max: 20 } }),
        targetName: faker.string.alpha({ length: { min: 10, max: 20 } }),
        tiers: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
          () =>
            Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
              faker.string.alpha({ length: { min: 10, max: 20 } }),
            ),
        ),
        tracked: faker.helpers.arrayElement([
          { id: faker.string.uuid(), name: faker.string.alpha({ length: { min: 10, max: 20 } }) },
          null,
        ]),
        trashId: faker.string.alpha({ length: { min: 10, max: 20 } }),
        unrefused: Array.from(
          { length: faker.number.int({ min: 1, max: 10 }) },
          (_, i) => i + 1,
        ).map(() => ({
          name: faker.string.alpha({ length: { min: 10, max: 20 } }),
          quality: faker.string.alpha({ length: { min: 10, max: 20 } }),
        })),
        upgradeUntil: faker.number.int(),
      })),
    }),
  ),
  ...overrideResponse,
});

export const getListTrashReviewsResponseMock = (
  overrideResponse: Partial<Extract<TrashReviewList, object>> = {},
): TrashReviewList => ({
  reviews: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      fields: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          commit: faker.string.alpha({ length: { min: 10, max: 20 } }),
          conflict: faker.datatype.boolean(),
          field: faker.string.alpha({ length: { min: 10, max: 20 } }),
          ...(faker.datatype.boolean()
            ? { reason: faker.string.alpha({ length: { min: 10, max: 20 } }) }
            : {}),
          ...(faker.datatype.boolean() ? { theirs: {} } : {}),
          ...(faker.datatype.boolean() ? { yours: {} } : {}),
        }),
      ),
      tracking: {
        app: faker.helpers.arrayElement(["radarr", "sonarr"] as const),
        changedHere: Array.from(
          { length: faker.number.int({ min: 1, max: 10 }) },
          (_, i) => i + 1,
        ).map(() => faker.string.alpha({ length: { min: 10, max: 20 } })),
        conflictSets: Array.from(
          { length: faker.number.int({ min: 1, max: 10 }) },
          (_, i) => i + 1,
        ).map(() =>
          Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
            faker.string.alpha({ length: { min: 10, max: 20 } }),
          ),
        ),
        ...(faker.datatype.boolean()
          ? { contentType: faker.string.alpha({ length: { min: 10, max: 20 } }) }
          : {}),
        ...(faker.datatype.boolean() ? { formatId: faker.string.uuid() } : {}),
        id: faker.string.uuid(),
        kind: faker.helpers.arrayElement(["format", "target", "naming"] as const),
        name: faker.string.alpha({ length: { min: 10, max: 20 } }),
        newChoices: Array.from(
          { length: faker.number.int({ min: 1, max: 10 }) },
          (_, i) => i + 1,
        ).map(() => ({
          name: faker.string.alpha({ length: { min: 10, max: 20 } }),
          trashId: faker.string.alpha({ length: { min: 10, max: 20 } }),
        })),
        removed: faker.datatype.boolean(),
        ...(faker.datatype.boolean()
          ? { scoreSet: faker.string.alpha({ length: { min: 10, max: 20 } }) }
          : {}),
        ...(faker.datatype.boolean() ? { targetId: faker.string.uuid() } : {}),
        trashId: faker.string.alpha({ length: { min: 10, max: 20 } }),
        waiting: faker.number.int({ min: 0 }),
      },
    }),
  ),
  ...overrideResponse,
});

export const getChooseTrashReviewsResponseMock = (
  overrideResponse: Partial<Extract<TrashChosen, object>> = {},
): TrashChosen => ({
  impact: {
    adjust: {
      bytes: faker.number.int(),
      lost: faker.number.int({ min: 0 }),
      nodes: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => faker.string.alpha({ length: { min: 10, max: 20 } }),
      ),
      seconds: faker.number.int({ min: 0 }),
      works: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          adds: faker.helpers.arrayElements(["stereo", "ac3"] as const),
          bytes: faker.number.int(),
          drops: {
            commentary: faker.number.int({ min: 0 }),
            languages: Array.from(
              { length: faker.number.int({ min: 1, max: 10 }) },
              (_, i) => i + 1,
            ).map(() => faker.string.alpha({ length: { min: 10, max: 20 } })),
          },
          lost: faker.datatype.boolean(),
          seconds: faker.number.int({ min: 0 }),
          title: faker.string.alpha({ length: { min: 10, max: 20 } }),
          workId: faker.string.uuid(),
        }),
      ),
    },
    downloading: faker.number.int({ min: 0 }),
    made: {
      bytes: faker.number.int({ min: 0 }),
      files: faker.number.int({ min: 0 }),
      matching: faker.number.int({ min: 0 }),
      nodes: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => faker.string.alpha({ length: { min: 10, max: 20 } }),
      ),
      rows: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          addedAt: faker.date.past().toISOString().slice(0, 19) + "Z",
          bytes: faker.number.int({ min: 0 }),
          files: faker.number.int({ min: 0 }),
          requested: faker.datatype.boolean(),
          seconds: faker.number.int({ min: 0 }),
          title: faker.string.alpha({ length: { min: 10, max: 20 } }),
          workId: faker.string.uuid(),
        }),
      ),
      seconds: faker.number.int({ min: 0 }),
      unconvertible: Array.from(
        { length: faker.number.int({ min: 1, max: 10 }) },
        (_, i) => i + 1,
      ).map(() => faker.string.uuid()),
      works: faker.number.int({ min: 0 }),
    },
    newlyWanted: faker.number.int({ min: 0 }),
    ownList: faker.number.int({ min: 0 }),
    remake: {
      older: faker.number.int({ min: 0 }),
      rows: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          addedAt: faker.date.past().toISOString().slice(0, 19) + "Z",
          bytes: faker.number.int({ min: 0 }),
          files: faker.number.int({ min: 0 }),
          requested: faker.datatype.boolean(),
          seconds: faker.number.int({ min: 0 }),
          title: faker.string.alpha({ length: { min: 10, max: 20 } }),
          workId: faker.string.uuid(),
        }),
      ),
    },
    renamed: faker.number.int({ min: 0 }),
    renames: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
      () => ({
        files: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
          () => ({
            fileId: faker.string.uuid(),
            from: faker.string.alpha({ length: { min: 10, max: 20 } }),
            to: faker.string.alpha({ length: { min: 10, max: 20 } }),
          }),
        ),
        title: faker.string.alpha({ length: { min: 10, max: 20 } }),
        workId: faker.string.uuid(),
      }),
    ),
    subtitles: {
      days: faker.number.int({ min: 0 }),
      dropped: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          deleted: faker.number.int({ min: 0 }),
          forced: faker.datatype.boolean(),
          language: faker.string.alpha({ length: { min: 10, max: 20 } }),
        }),
      ),
      gained: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          forced: faker.datatype.boolean(),
          language: faker.string.alpha({ length: { min: 10, max: 20 } }),
          needScan: faker.number.int({ min: 0 }),
          searches: faker.number.int({ min: 0 }),
        }),
      ),
    },
    unwanted: { bytes: faker.number.int({ min: 0 }), files: faker.number.int({ min: 0 }) },
    works: faker.number.int({ min: 0 }),
  },
  ...overrideResponse,
});

export const getUpdateTrashSettingsResponseSettingDurationFieldMock = (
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

export const getUpdateTrashSettingsResponseSettingCountFieldMock = (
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

export const getUpdateTrashSettingsResponseSettingChoiceFieldMock = (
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

export const getUpdateTrashSettingsResponseSettingWindowFieldMock = (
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

export const getUpdateTrashSettingsResponseSettingListenFieldMock = (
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

export const getUpdateTrashSettingsResponseSettingSwitchFieldMock = (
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

export const getUpdateTrashSettingsResponseSettingRateFieldMock = (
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

export const getUpdateTrashSettingsResponseSettingAddressFieldMock = (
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

export const getUpdateTrashSettingsResponseSettingFolderFieldMock = (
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

export const getUpdateTrashSettingsResponseSettingFileFieldMock = (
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

export const getUpdateTrashSettingsResponseSettingSpaceFieldMock = (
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

export const getUpdateTrashSettingsResponseSettingTemplateFieldMock = (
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

export const getUpdateTrashSettingsResponseSettingListFieldMock = (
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

export const getUpdateTrashSettingsResponseSettingSizeFieldMock = (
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

export const getUpdateTrashSettingsResponseSettingIPFieldMock = (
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

export const getUpdateTrashSettingsResponseSettingLimitFieldMock = (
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

export const getUpdateTrashSettingsResponseSettingZoneFieldMock = (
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

export const getUpdateTrashSettingsResponseMock = (
  overrideResponse: Partial<Extract<TrashStatus, object>> = {},
): TrashStatus => ({
  apps: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    app: faker.helpers.arrayElement(["radarr", "sonarr"] as const),
    contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
  })),
  behind: faker.datatype.boolean(),
  changedHere: faker.number.int({ min: 0 }),
  checkedAt: faker.helpers.arrayElement([faker.date.past().toISOString().slice(0, 19) + "Z", null]),
  commit: faker.string.alpha({ length: { min: 10, max: 20 } }),
  date: faker.helpers.arrayElement([faker.date.past().toISOString().slice(0, 19) + "Z", null]),
  failure: faker.helpers.arrayElement([faker.string.alpha({ length: { min: 10, max: 20 } }), null]),
  missing: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  newChoices: faker.number.int({ min: 0 }),
  reviews: faker.number.int({ min: 0 }),
  settings: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.helpers.arrayElement([
      { ...getUpdateTrashSettingsResponseSettingDurationFieldMock() },
      { ...getUpdateTrashSettingsResponseSettingCountFieldMock() },
      { ...getUpdateTrashSettingsResponseSettingChoiceFieldMock() },
      { ...getUpdateTrashSettingsResponseSettingWindowFieldMock() },
      { ...getUpdateTrashSettingsResponseSettingListenFieldMock() },
      { ...getUpdateTrashSettingsResponseSettingSwitchFieldMock() },
      { ...getUpdateTrashSettingsResponseSettingRateFieldMock() },
      { ...getUpdateTrashSettingsResponseSettingAddressFieldMock() },
      { ...getUpdateTrashSettingsResponseSettingFolderFieldMock() },
      { ...getUpdateTrashSettingsResponseSettingFileFieldMock() },
      { ...getUpdateTrashSettingsResponseSettingSpaceFieldMock() },
      { ...getUpdateTrashSettingsResponseSettingTemplateFieldMock() },
      { ...getUpdateTrashSettingsResponseSettingListFieldMock() },
      { ...getUpdateTrashSettingsResponseSettingSizeFieldMock() },
      { ...getUpdateTrashSettingsResponseSettingIPFieldMock() },
      { ...getUpdateTrashSettingsResponseSettingLimitFieldMock() },
      { ...getUpdateTrashSettingsResponseSettingZoneFieldMock() },
    ]),
  ),
  tracked: {
    fileNames: faker.number.int({ min: 0 }),
    formats: faker.number.int({ min: 0 }),
    targets: faker.number.int({ min: 0 }),
  },
  ...overrideResponse,
});

export const getAddTrashTargetResponseMock = (
  overrideResponse: Partial<Extract<TrashTargetAdded, object>> = {},
): TrashTargetAdded => ({
  impact: {
    adjust: {
      bytes: faker.number.int(),
      lost: faker.number.int({ min: 0 }),
      nodes: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => faker.string.alpha({ length: { min: 10, max: 20 } }),
      ),
      seconds: faker.number.int({ min: 0 }),
      works: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          adds: faker.helpers.arrayElements(["stereo", "ac3"] as const),
          bytes: faker.number.int(),
          drops: {
            commentary: faker.number.int({ min: 0 }),
            languages: Array.from(
              { length: faker.number.int({ min: 1, max: 10 }) },
              (_, i) => i + 1,
            ).map(() => faker.string.alpha({ length: { min: 10, max: 20 } })),
          },
          lost: faker.datatype.boolean(),
          seconds: faker.number.int({ min: 0 }),
          title: faker.string.alpha({ length: { min: 10, max: 20 } }),
          workId: faker.string.uuid(),
        }),
      ),
    },
    downloading: faker.number.int({ min: 0 }),
    made: {
      bytes: faker.number.int({ min: 0 }),
      files: faker.number.int({ min: 0 }),
      matching: faker.number.int({ min: 0 }),
      nodes: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => faker.string.alpha({ length: { min: 10, max: 20 } }),
      ),
      rows: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          addedAt: faker.date.past().toISOString().slice(0, 19) + "Z",
          bytes: faker.number.int({ min: 0 }),
          files: faker.number.int({ min: 0 }),
          requested: faker.datatype.boolean(),
          seconds: faker.number.int({ min: 0 }),
          title: faker.string.alpha({ length: { min: 10, max: 20 } }),
          workId: faker.string.uuid(),
        }),
      ),
      seconds: faker.number.int({ min: 0 }),
      unconvertible: Array.from(
        { length: faker.number.int({ min: 1, max: 10 }) },
        (_, i) => i + 1,
      ).map(() => faker.string.uuid()),
      works: faker.number.int({ min: 0 }),
    },
    newlyWanted: faker.number.int({ min: 0 }),
    ownList: faker.number.int({ min: 0 }),
    remake: {
      older: faker.number.int({ min: 0 }),
      rows: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          addedAt: faker.date.past().toISOString().slice(0, 19) + "Z",
          bytes: faker.number.int({ min: 0 }),
          files: faker.number.int({ min: 0 }),
          requested: faker.datatype.boolean(),
          seconds: faker.number.int({ min: 0 }),
          title: faker.string.alpha({ length: { min: 10, max: 20 } }),
          workId: faker.string.uuid(),
        }),
      ),
    },
    renamed: faker.number.int({ min: 0 }),
    renames: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
      () => ({
        files: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
          () => ({
            fileId: faker.string.uuid(),
            from: faker.string.alpha({ length: { min: 10, max: 20 } }),
            to: faker.string.alpha({ length: { min: 10, max: 20 } }),
          }),
        ),
        title: faker.string.alpha({ length: { min: 10, max: 20 } }),
        workId: faker.string.uuid(),
      }),
    ),
    subtitles: {
      days: faker.number.int({ min: 0 }),
      dropped: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          deleted: faker.number.int({ min: 0 }),
          forced: faker.datatype.boolean(),
          language: faker.string.alpha({ length: { min: 10, max: 20 } }),
        }),
      ),
      gained: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          forced: faker.datatype.boolean(),
          language: faker.string.alpha({ length: { min: 10, max: 20 } }),
          needScan: faker.number.int({ min: 0 }),
          searches: faker.number.int({ min: 0 }),
        }),
      ),
    },
    unwanted: { bytes: faker.number.int({ min: 0 }), files: faker.number.int({ min: 0 }) },
    works: faker.number.int({ min: 0 }),
  },
  target: { id: faker.string.uuid(), name: faker.string.alpha({ length: { min: 10, max: 20 } }) },
  ...overrideResponse,
});

export const getListTrashTrackingResponseMock = (
  overrideResponse: Partial<Extract<TrashTrackingList, object>> = {},
): TrashTrackingList => ({
  tracking: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      app: faker.helpers.arrayElement(["radarr", "sonarr"] as const),
      changedHere: Array.from(
        { length: faker.number.int({ min: 1, max: 10 }) },
        (_, i) => i + 1,
      ).map(() => faker.string.alpha({ length: { min: 10, max: 20 } })),
      conflictSets: Array.from(
        { length: faker.number.int({ min: 1, max: 10 }) },
        (_, i) => i + 1,
      ).map(() =>
        Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
          faker.string.alpha({ length: { min: 10, max: 20 } }),
        ),
      ),
      ...(faker.datatype.boolean()
        ? { contentType: faker.string.alpha({ length: { min: 10, max: 20 } }) }
        : {}),
      ...(faker.datatype.boolean() ? { formatId: faker.string.uuid() } : {}),
      id: faker.string.uuid(),
      kind: faker.helpers.arrayElement(["format", "target", "naming"] as const),
      name: faker.string.alpha({ length: { min: 10, max: 20 } }),
      newChoices: Array.from(
        { length: faker.number.int({ min: 1, max: 10 }) },
        (_, i) => i + 1,
      ).map(() => ({
        name: faker.string.alpha({ length: { min: 10, max: 20 } }),
        trashId: faker.string.alpha({ length: { min: 10, max: 20 } }),
      })),
      removed: faker.datatype.boolean(),
      ...(faker.datatype.boolean()
        ? { scoreSet: faker.string.alpha({ length: { min: 10, max: 20 } }) }
        : {}),
      ...(faker.datatype.boolean() ? { targetId: faker.string.uuid() } : {}),
      trashId: faker.string.alpha({ length: { min: 10, max: 20 } }),
      waiting: faker.number.int({ min: 0 }),
    }),
  ),
  ...overrideResponse,
});

export const getGetTrashGuidesMockHandler = (
  overrideResponse?:
    | TrashStatus
    | ((info: Parameters<Parameters<typeof http.get>[1]>[0]) => Promise<TrashStatus> | TrashStatus),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/trash-guides",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getGetTrashGuidesResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getCheckTrashGuidesMockHandler = (
  overrideResponse?:
    | TrashCheckStarted
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<TrashCheckStarted> | TrashCheckStarted),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/trash-guides/check",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getCheckTrashGuidesResponseMock(),
        { status: 202 },
      );
    },
    options,
  );
};

export const getSetTrashFileNamesMockHandler = (
  overrideResponse?:
    | TrashFileNamesSet
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<TrashFileNamesSet> | TrashFileNamesSet),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/trash-guides/file-names",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getSetTrashFileNamesResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getSaveTrashFirstRunMockHandler = (
  overrideResponse?:
    | TrashFirstRunSaved
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<TrashFirstRunSaved> | TrashFirstRunSaved),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/trash-guides/first-run",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getSaveTrashFirstRunResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getListTrashQualityProfilesMockHandler = (
  overrideResponse?:
    | TrashQualityProfiles
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<TrashQualityProfiles> | TrashQualityProfiles),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/trash-guides/quality-profiles",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getListTrashQualityProfilesResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getListTrashReviewsMockHandler = (
  overrideResponse?:
    | TrashReviewList
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<TrashReviewList> | TrashReviewList),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/trash-guides/reviews",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getListTrashReviewsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getChooseTrashReviewsMockHandler = (
  overrideResponse?:
    | TrashChosen
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<TrashChosen> | TrashChosen),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/trash-guides/reviews",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getChooseTrashReviewsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getUpdateTrashSettingsMockHandler = (
  overrideResponse?:
    | TrashStatus
    | ((
        info: Parameters<Parameters<typeof http.patch>[1]>[0],
      ) => Promise<TrashStatus> | TrashStatus),
  options?: RequestHandlerOptions,
) => {
  return http.patch(
    "*/api/v1/trash-guides/settings",
    async (info: Parameters<Parameters<typeof http.patch>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getUpdateTrashSettingsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getAddTrashTargetMockHandler = (
  overrideResponse?:
    | TrashTargetAdded
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<TrashTargetAdded> | TrashTargetAdded),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/trash-guides/targets",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getAddTrashTargetResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getListTrashTrackingMockHandler = (
  overrideResponse?:
    | TrashTrackingList
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<TrashTrackingList> | TrashTrackingList),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/trash-guides/tracking",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getListTrashTrackingResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getStopTrashTrackingMockHandler = (
  overrideResponse?:
    | void
    | ((info: Parameters<Parameters<typeof http.delete>[1]>[0]) => Promise<void> | void),
  options?: RequestHandlerOptions,
) => {
  return http.delete(
    "*/api/v1/trash-guides/tracking/:trackingId",
    async (info: Parameters<Parameters<typeof http.delete>[1]>[0]) => {
      if (typeof overrideResponse === "function") {
        await overrideResponse(info);
      }

      return new HttpResponse(null, { status: 204 });
    },
    options,
  );
};
export const getTrashMock = () => [
  getGetTrashGuidesMockHandler(),
  getCheckTrashGuidesMockHandler(),
  getSetTrashFileNamesMockHandler(),
  getSaveTrashFirstRunMockHandler(),
  getListTrashQualityProfilesMockHandler(),
  getListTrashReviewsMockHandler(),
  getChooseTrashReviewsMockHandler(),
  getUpdateTrashSettingsMockHandler(),
  getAddTrashTargetMockHandler(),
  getListTrashTrackingMockHandler(),
  getStopTrashTrackingMockHandler(),
];
