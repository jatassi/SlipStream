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
  TrackersGoal,
  TrackersGoalsPreview,
  TrackersRouteList,
  TrackersSettings,
  TrackersTracker,
  TrackersTrackerList,
  TrackersTrackerPage,
  TrackersWindowList,
} from "../../model";

export const getPreviewSeedingGoalsResponseMock = (
  overrideResponse: Partial<Extract<TrackersGoalsPreview, object>> = {},
): TrackersGoalsPreview => ({
  acts: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    action: faker.helpers.arrayElement(["pause", "remove", "remove-delete"] as const),
    torrent: {
      id: faker.string.uuid(),
      name: faker.string.alpha({ length: { min: 10, max: 20 } }),
      tracker: faker.helpers.arrayElement([
        { id: faker.string.uuid(), name: faker.string.alpha({ length: { min: 10, max: 20 } }) },
        null,
      ]),
    },
  })),
  kept: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    torrent: {
      id: faker.string.uuid(),
      name: faker.string.alpha({ length: { min: 10, max: 20 } }),
      tracker: faker.helpers.arrayElement([
        { id: faker.string.uuid(), name: faker.string.alpha({ length: { min: 10, max: 20 } }) },
        null,
      ]),
    },
    why: faker.helpers.arrayElement(["not-imported", "draining"] as const),
  })),
  waits: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    torrent: {
      id: faker.string.uuid(),
      name: faker.string.alpha({ length: { min: 10, max: 20 } }),
      tracker: faker.helpers.arrayElement([
        { id: faker.string.uuid(), name: faker.string.alpha({ length: { min: 10, max: 20 } }) },
        null,
      ]),
    },
    why: faker.helpers.arrayElement([
      "removing",
      "resumed",
      "ran",
      "incomplete",
      "grab-downloading",
      "grab-importing",
      "import-waiting",
      "reconciling",
    ] as const),
  })),
  ...overrideResponse,
});

export const getListTrackersResponseMock = (
  overrideResponse: Partial<Extract<TrackersTrackerList, object>> = {},
): TrackersTrackerList => ({
  trackers: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      counts: {
        atRisk: faker.number.int({ min: 0 }),
        goalMet: faker.number.int({ min: 0 }),
        owing: faker.number.int({ min: 0 }),
        seeding: faker.number.int({ min: 0 }),
        torrents: faker.number.int({ min: 0 }),
      },
      goal: faker.helpers.arrayElement([
        {
          action: faker.helpers.arrayElement([
            faker.helpers.arrayElement(["pause", "remove", "remove-delete"] as const),
            null,
          ]),
          combine: faker.helpers.arrayElement(["first", "both", "forever"] as const),
          ratio: faker.helpers.arrayElement([faker.number.float({ fractionDigits: 2 }), null]),
          seedSeconds: faker.helpers.arrayElement([faker.number.int(), null]),
        },
        null,
      ]),
      hosts: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => faker.string.alpha({ length: { min: 10, max: 20 } }),
      ),
      id: faker.string.uuid(),
      indexerIds: Array.from(
        { length: faker.number.int({ min: 1, max: 10 }) },
        (_, i) => i + 1,
      ).map(() => faker.string.alpha({ length: { min: 10, max: 20 } })),
      keys: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
        faker.string.alpha({ length: { min: 10, max: 20 } }),
      ),
      name: faker.string.alpha({ length: { min: 10, max: 20 } }),
      privacy: faker.helpers.arrayElement([
        "private",
        "semi-private",
        "public",
        "unknown",
      ] as const),
      rule: faker.helpers.arrayElement([
        {
          clears: faker.helpers.arrayElement(["time", "ratio", "either", "both"] as const),
          ratio: faker.helpers.arrayElement([faker.number.float({ fractionDigits: 2 }), null]),
          seedSeconds: faker.helpers.arrayElement([faker.number.int(), null]),
          source: faker.helpers.arrayElement(["releases", "admin"] as const),
        },
        null,
      ]),
    }),
  ),
  ...overrideResponse,
});

export const getGetDefaultGoalResponseMock = (
  overrideResponse: Partial<Extract<TrackersGoal, object>> = {},
): TrackersGoal => ({
  action: faker.helpers.arrayElement([
    faker.helpers.arrayElement(["pause", "remove", "remove-delete"] as const),
    null,
  ]),
  combine: faker.helpers.arrayElement(["first", "both", "forever"] as const),
  ratio: faker.helpers.arrayElement([faker.number.float({ fractionDigits: 2 }), null]),
  seedSeconds: faker.helpers.arrayElement([faker.number.int(), null]),
  ...overrideResponse,
});

export const getSetDefaultGoalResponseMock = (
  overrideResponse: Partial<Extract<TrackersGoal, object>> = {},
): TrackersGoal => ({
  action: faker.helpers.arrayElement([
    faker.helpers.arrayElement(["pause", "remove", "remove-delete"] as const),
    null,
  ]),
  combine: faker.helpers.arrayElement(["first", "both", "forever"] as const),
  ratio: faker.helpers.arrayElement([faker.number.float({ fractionDigits: 2 }), null]),
  seedSeconds: faker.helpers.arrayElement([faker.number.int(), null]),
  ...overrideResponse,
});

export const getGetSeedingSettingsResponseSettingDurationFieldMock = (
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

export const getGetSeedingSettingsResponseSettingCountFieldMock = (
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

export const getGetSeedingSettingsResponseSettingChoiceFieldMock = (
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

export const getGetSeedingSettingsResponseSettingWindowFieldMock = (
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

export const getGetSeedingSettingsResponseSettingListenFieldMock = (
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

export const getGetSeedingSettingsResponseSettingSwitchFieldMock = (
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

export const getGetSeedingSettingsResponseSettingRateFieldMock = (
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

export const getGetSeedingSettingsResponseSettingAddressFieldMock = (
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

export const getGetSeedingSettingsResponseSettingFolderFieldMock = (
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

export const getGetSeedingSettingsResponseSettingFileFieldMock = (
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

export const getGetSeedingSettingsResponseSettingSpaceFieldMock = (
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

export const getGetSeedingSettingsResponseSettingTemplateFieldMock = (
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

export const getGetSeedingSettingsResponseSettingListFieldMock = (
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

export const getGetSeedingSettingsResponseSettingSizeFieldMock = (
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

export const getGetSeedingSettingsResponseSettingIPFieldMock = (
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

export const getGetSeedingSettingsResponseSettingLimitFieldMock = (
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

export const getGetSeedingSettingsResponseSettingZoneFieldMock = (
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

export const getGetSeedingSettingsResponseMock = (
  overrideResponse: Partial<Extract<TrackersSettings, object>> = {},
): TrackersSettings => ({
  settings: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.helpers.arrayElement([
      { ...getGetSeedingSettingsResponseSettingDurationFieldMock() },
      { ...getGetSeedingSettingsResponseSettingCountFieldMock() },
      { ...getGetSeedingSettingsResponseSettingChoiceFieldMock() },
      { ...getGetSeedingSettingsResponseSettingWindowFieldMock() },
      { ...getGetSeedingSettingsResponseSettingListenFieldMock() },
      { ...getGetSeedingSettingsResponseSettingSwitchFieldMock() },
      { ...getGetSeedingSettingsResponseSettingRateFieldMock() },
      { ...getGetSeedingSettingsResponseSettingAddressFieldMock() },
      { ...getGetSeedingSettingsResponseSettingFolderFieldMock() },
      { ...getGetSeedingSettingsResponseSettingFileFieldMock() },
      { ...getGetSeedingSettingsResponseSettingSpaceFieldMock() },
      { ...getGetSeedingSettingsResponseSettingTemplateFieldMock() },
      { ...getGetSeedingSettingsResponseSettingListFieldMock() },
      { ...getGetSeedingSettingsResponseSettingSizeFieldMock() },
      { ...getGetSeedingSettingsResponseSettingIPFieldMock() },
      { ...getGetSeedingSettingsResponseSettingLimitFieldMock() },
      { ...getGetSeedingSettingsResponseSettingZoneFieldMock() },
    ]),
  ),
  ...overrideResponse,
});

export const getUpdateSeedingSettingsResponseSettingDurationFieldMock = (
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

export const getUpdateSeedingSettingsResponseSettingCountFieldMock = (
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

export const getUpdateSeedingSettingsResponseSettingChoiceFieldMock = (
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

export const getUpdateSeedingSettingsResponseSettingWindowFieldMock = (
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

export const getUpdateSeedingSettingsResponseSettingListenFieldMock = (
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

export const getUpdateSeedingSettingsResponseSettingSwitchFieldMock = (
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

export const getUpdateSeedingSettingsResponseSettingRateFieldMock = (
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

export const getUpdateSeedingSettingsResponseSettingAddressFieldMock = (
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

export const getUpdateSeedingSettingsResponseSettingFolderFieldMock = (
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

export const getUpdateSeedingSettingsResponseSettingFileFieldMock = (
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

export const getUpdateSeedingSettingsResponseSettingSpaceFieldMock = (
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

export const getUpdateSeedingSettingsResponseSettingTemplateFieldMock = (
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

export const getUpdateSeedingSettingsResponseSettingListFieldMock = (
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

export const getUpdateSeedingSettingsResponseSettingSizeFieldMock = (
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

export const getUpdateSeedingSettingsResponseSettingIPFieldMock = (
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

export const getUpdateSeedingSettingsResponseSettingLimitFieldMock = (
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

export const getUpdateSeedingSettingsResponseSettingZoneFieldMock = (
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

export const getUpdateSeedingSettingsResponseMock = (
  overrideResponse: Partial<Extract<TrackersSettings, object>> = {},
): TrackersSettings => ({
  settings: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.helpers.arrayElement([
      { ...getUpdateSeedingSettingsResponseSettingDurationFieldMock() },
      { ...getUpdateSeedingSettingsResponseSettingCountFieldMock() },
      { ...getUpdateSeedingSettingsResponseSettingChoiceFieldMock() },
      { ...getUpdateSeedingSettingsResponseSettingWindowFieldMock() },
      { ...getUpdateSeedingSettingsResponseSettingListenFieldMock() },
      { ...getUpdateSeedingSettingsResponseSettingSwitchFieldMock() },
      { ...getUpdateSeedingSettingsResponseSettingRateFieldMock() },
      { ...getUpdateSeedingSettingsResponseSettingAddressFieldMock() },
      { ...getUpdateSeedingSettingsResponseSettingFolderFieldMock() },
      { ...getUpdateSeedingSettingsResponseSettingFileFieldMock() },
      { ...getUpdateSeedingSettingsResponseSettingSpaceFieldMock() },
      { ...getUpdateSeedingSettingsResponseSettingTemplateFieldMock() },
      { ...getUpdateSeedingSettingsResponseSettingListFieldMock() },
      { ...getUpdateSeedingSettingsResponseSettingSizeFieldMock() },
      { ...getUpdateSeedingSettingsResponseSettingIPFieldMock() },
      { ...getUpdateSeedingSettingsResponseSettingLimitFieldMock() },
      { ...getUpdateSeedingSettingsResponseSettingZoneFieldMock() },
    ]),
  ),
  ...overrideResponse,
});

export const getGetTrackerResponseMock = (
  overrideResponse: Partial<Extract<TrackersTrackerPage, object>> = {},
): TrackersTrackerPage => ({
  attention: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      level: faker.helpers.arrayElement(["warn", "info"] as const),
      text: faker.string.alpha({ length: { min: 10, max: 20 } }),
    }),
  ),
  goal: faker.helpers.arrayElement([
    {
      action: faker.helpers.arrayElement([
        faker.helpers.arrayElement(["pause", "remove", "remove-delete"] as const),
        null,
      ]),
      combine: faker.helpers.arrayElement(["first", "both", "forever"] as const),
      ratio: faker.helpers.arrayElement([faker.number.float({ fractionDigits: 2 }), null]),
      seedSeconds: faker.helpers.arrayElement([faker.number.int(), null]),
    },
    null,
  ]),
  hosts: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  id: faker.string.uuid(),
  indexerIds: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  keys: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  name: faker.string.alpha({ length: { min: 10, max: 20 } }),
  privacy: faker.helpers.arrayElement(["private", "semi-private", "public", "unknown"] as const),
  rule: faker.helpers.arrayElement([
    {
      clears: faker.helpers.arrayElement(["time", "ratio", "either", "both"] as const),
      ratio: faker.helpers.arrayElement([faker.number.float({ fractionDigits: 2 }), null]),
      seedSeconds: faker.helpers.arrayElement([faker.number.int(), null]),
      source: faker.helpers.arrayElement(["releases", "admin"] as const),
    },
    null,
  ]),
  stats: {
    downloaded: faker.number.int({ min: 0 }),
    grabs30d: faker.number.int({ min: 0 }),
    owing: faker.number.int({ min: 0 }),
    ratio: faker.number.float({ min: 0, fractionDigits: 2 }),
    seedingBytes: faker.number.int({ min: 0 }),
    torrents: faker.number.int({ min: 0 }),
    uploaded: faker.number.int({ min: 0 }),
  },
  ...overrideResponse,
});

export const getRenameTrackerResponseMock = (
  overrideResponse: Partial<Extract<TrackersTracker, object>> = {},
): TrackersTracker => ({
  goal: faker.helpers.arrayElement([
    {
      action: faker.helpers.arrayElement([
        faker.helpers.arrayElement(["pause", "remove", "remove-delete"] as const),
        null,
      ]),
      combine: faker.helpers.arrayElement(["first", "both", "forever"] as const),
      ratio: faker.helpers.arrayElement([faker.number.float({ fractionDigits: 2 }), null]),
      seedSeconds: faker.helpers.arrayElement([faker.number.int(), null]),
    },
    null,
  ]),
  hosts: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  id: faker.string.uuid(),
  indexerIds: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  keys: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  name: faker.string.alpha({ length: { min: 10, max: 20 } }),
  privacy: faker.helpers.arrayElement(["private", "semi-private", "public", "unknown"] as const),
  rule: faker.helpers.arrayElement([
    {
      clears: faker.helpers.arrayElement(["time", "ratio", "either", "both"] as const),
      ratio: faker.helpers.arrayElement([faker.number.float({ fractionDigits: 2 }), null]),
      seedSeconds: faker.helpers.arrayElement([faker.number.int(), null]),
      source: faker.helpers.arrayElement(["releases", "admin"] as const),
    },
    null,
  ]),
  ...overrideResponse,
});

export const getClearTrackerGoalResponseMock = (
  overrideResponse: Partial<Extract<TrackersTracker, object>> = {},
): TrackersTracker => ({
  goal: faker.helpers.arrayElement([
    {
      action: faker.helpers.arrayElement([
        faker.helpers.arrayElement(["pause", "remove", "remove-delete"] as const),
        null,
      ]),
      combine: faker.helpers.arrayElement(["first", "both", "forever"] as const),
      ratio: faker.helpers.arrayElement([faker.number.float({ fractionDigits: 2 }), null]),
      seedSeconds: faker.helpers.arrayElement([faker.number.int(), null]),
    },
    null,
  ]),
  hosts: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  id: faker.string.uuid(),
  indexerIds: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  keys: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  name: faker.string.alpha({ length: { min: 10, max: 20 } }),
  privacy: faker.helpers.arrayElement(["private", "semi-private", "public", "unknown"] as const),
  rule: faker.helpers.arrayElement([
    {
      clears: faker.helpers.arrayElement(["time", "ratio", "either", "both"] as const),
      ratio: faker.helpers.arrayElement([faker.number.float({ fractionDigits: 2 }), null]),
      seedSeconds: faker.helpers.arrayElement([faker.number.int(), null]),
      source: faker.helpers.arrayElement(["releases", "admin"] as const),
    },
    null,
  ]),
  ...overrideResponse,
});

export const getSetTrackerGoalResponseMock = (
  overrideResponse: Partial<Extract<TrackersTracker, object>> = {},
): TrackersTracker => ({
  goal: faker.helpers.arrayElement([
    {
      action: faker.helpers.arrayElement([
        faker.helpers.arrayElement(["pause", "remove", "remove-delete"] as const),
        null,
      ]),
      combine: faker.helpers.arrayElement(["first", "both", "forever"] as const),
      ratio: faker.helpers.arrayElement([faker.number.float({ fractionDigits: 2 }), null]),
      seedSeconds: faker.helpers.arrayElement([faker.number.int(), null]),
    },
    null,
  ]),
  hosts: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  id: faker.string.uuid(),
  indexerIds: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  keys: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  name: faker.string.alpha({ length: { min: 10, max: 20 } }),
  privacy: faker.helpers.arrayElement(["private", "semi-private", "public", "unknown"] as const),
  rule: faker.helpers.arrayElement([
    {
      clears: faker.helpers.arrayElement(["time", "ratio", "either", "both"] as const),
      ratio: faker.helpers.arrayElement([faker.number.float({ fractionDigits: 2 }), null]),
      seedSeconds: faker.helpers.arrayElement([faker.number.int(), null]),
      source: faker.helpers.arrayElement(["releases", "admin"] as const),
    },
    null,
  ]),
  ...overrideResponse,
});

export const getMergeTrackerResponseMock = (
  overrideResponse: Partial<Extract<TrackersTracker, object>> = {},
): TrackersTracker => ({
  goal: faker.helpers.arrayElement([
    {
      action: faker.helpers.arrayElement([
        faker.helpers.arrayElement(["pause", "remove", "remove-delete"] as const),
        null,
      ]),
      combine: faker.helpers.arrayElement(["first", "both", "forever"] as const),
      ratio: faker.helpers.arrayElement([faker.number.float({ fractionDigits: 2 }), null]),
      seedSeconds: faker.helpers.arrayElement([faker.number.int(), null]),
    },
    null,
  ]),
  hosts: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  id: faker.string.uuid(),
  indexerIds: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  keys: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  name: faker.string.alpha({ length: { min: 10, max: 20 } }),
  privacy: faker.helpers.arrayElement(["private", "semi-private", "public", "unknown"] as const),
  rule: faker.helpers.arrayElement([
    {
      clears: faker.helpers.arrayElement(["time", "ratio", "either", "both"] as const),
      ratio: faker.helpers.arrayElement([faker.number.float({ fractionDigits: 2 }), null]),
      seedSeconds: faker.helpers.arrayElement([faker.number.int(), null]),
      source: faker.helpers.arrayElement(["releases", "admin"] as const),
    },
    null,
  ]),
  ...overrideResponse,
});

export const getListTrackerRoutesResponseMock = (
  overrideResponse: Partial<Extract<TrackersRouteList, object>> = {},
): TrackersRouteList => ({
  routes: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      default: faker.helpers.arrayElement([
        {
          ...(faker.datatype.boolean() ? { clientId: faker.string.uuid() } : {}),
          nodeId: faker.string.uuid(),
        },
        null,
      ]),
      homeNodeId: faker.string.uuid(),
      skipped: faker.datatype.boolean(),
      stored: faker.helpers.arrayElement([
        {
          ...(faker.datatype.boolean() ? { builtInOn: faker.string.uuid() } : {}),
          ...(faker.datatype.boolean() ? { clientId: faker.string.uuid() } : {}),
        },
        null,
      ]),
      to: faker.helpers.arrayElement([
        {
          ...(faker.datatype.boolean() ? { clientId: faker.string.uuid() } : {}),
          nodeId: faker.string.uuid(),
        },
        null,
      ]),
    }),
  ),
  ...overrideResponse,
});

export const getClearTrackerRouteResponseMock = (
  overrideResponse: Partial<Extract<TrackersRouteList, object>> = {},
): TrackersRouteList => ({
  routes: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      default: faker.helpers.arrayElement([
        {
          ...(faker.datatype.boolean() ? { clientId: faker.string.uuid() } : {}),
          nodeId: faker.string.uuid(),
        },
        null,
      ]),
      homeNodeId: faker.string.uuid(),
      skipped: faker.datatype.boolean(),
      stored: faker.helpers.arrayElement([
        {
          ...(faker.datatype.boolean() ? { builtInOn: faker.string.uuid() } : {}),
          ...(faker.datatype.boolean() ? { clientId: faker.string.uuid() } : {}),
        },
        null,
      ]),
      to: faker.helpers.arrayElement([
        {
          ...(faker.datatype.boolean() ? { clientId: faker.string.uuid() } : {}),
          nodeId: faker.string.uuid(),
        },
        null,
      ]),
    }),
  ),
  ...overrideResponse,
});

export const getSetTrackerRouteResponseMock = (
  overrideResponse: Partial<Extract<TrackersRouteList, object>> = {},
): TrackersRouteList => ({
  routes: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      default: faker.helpers.arrayElement([
        {
          ...(faker.datatype.boolean() ? { clientId: faker.string.uuid() } : {}),
          nodeId: faker.string.uuid(),
        },
        null,
      ]),
      homeNodeId: faker.string.uuid(),
      skipped: faker.datatype.boolean(),
      stored: faker.helpers.arrayElement([
        {
          ...(faker.datatype.boolean() ? { builtInOn: faker.string.uuid() } : {}),
          ...(faker.datatype.boolean() ? { clientId: faker.string.uuid() } : {}),
        },
        null,
      ]),
      to: faker.helpers.arrayElement([
        {
          ...(faker.datatype.boolean() ? { clientId: faker.string.uuid() } : {}),
          nodeId: faker.string.uuid(),
        },
        null,
      ]),
    }),
  ),
  ...overrideResponse,
});

export const getClearTrackerRuleResponseMock = (
  overrideResponse: Partial<Extract<TrackersTracker, object>> = {},
): TrackersTracker => ({
  goal: faker.helpers.arrayElement([
    {
      action: faker.helpers.arrayElement([
        faker.helpers.arrayElement(["pause", "remove", "remove-delete"] as const),
        null,
      ]),
      combine: faker.helpers.arrayElement(["first", "both", "forever"] as const),
      ratio: faker.helpers.arrayElement([faker.number.float({ fractionDigits: 2 }), null]),
      seedSeconds: faker.helpers.arrayElement([faker.number.int(), null]),
    },
    null,
  ]),
  hosts: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  id: faker.string.uuid(),
  indexerIds: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  keys: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  name: faker.string.alpha({ length: { min: 10, max: 20 } }),
  privacy: faker.helpers.arrayElement(["private", "semi-private", "public", "unknown"] as const),
  rule: faker.helpers.arrayElement([
    {
      clears: faker.helpers.arrayElement(["time", "ratio", "either", "both"] as const),
      ratio: faker.helpers.arrayElement([faker.number.float({ fractionDigits: 2 }), null]),
      seedSeconds: faker.helpers.arrayElement([faker.number.int(), null]),
      source: faker.helpers.arrayElement(["releases", "admin"] as const),
    },
    null,
  ]),
  ...overrideResponse,
});

export const getSetTrackerRuleResponseMock = (
  overrideResponse: Partial<Extract<TrackersTracker, object>> = {},
): TrackersTracker => ({
  goal: faker.helpers.arrayElement([
    {
      action: faker.helpers.arrayElement([
        faker.helpers.arrayElement(["pause", "remove", "remove-delete"] as const),
        null,
      ]),
      combine: faker.helpers.arrayElement(["first", "both", "forever"] as const),
      ratio: faker.helpers.arrayElement([faker.number.float({ fractionDigits: 2 }), null]),
      seedSeconds: faker.helpers.arrayElement([faker.number.int(), null]),
    },
    null,
  ]),
  hosts: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  id: faker.string.uuid(),
  indexerIds: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  keys: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  name: faker.string.alpha({ length: { min: 10, max: 20 } }),
  privacy: faker.helpers.arrayElement(["private", "semi-private", "public", "unknown"] as const),
  rule: faker.helpers.arrayElement([
    {
      clears: faker.helpers.arrayElement(["time", "ratio", "either", "both"] as const),
      ratio: faker.helpers.arrayElement([faker.number.float({ fractionDigits: 2 }), null]),
      seedSeconds: faker.helpers.arrayElement([faker.number.int(), null]),
      source: faker.helpers.arrayElement(["releases", "admin"] as const),
    },
    null,
  ]),
  ...overrideResponse,
});

export const getListTrackerWindowsResponseMock = (
  overrideResponse: Partial<Extract<TrackersWindowList, object>> = {},
): TrackersWindowList => ({
  nextOffset: faker.helpers.arrayElement([faker.number.int(), null]),
  windows: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      atRisk: faker.helpers.arrayElement(["no", "yes", "unknown"] as const),
      closedAt: faker.helpers.arrayElement([
        faker.date.past().toISOString().slice(0, 19) + "Z",
        null,
      ]),
      infoHash: faker.helpers.fromRegExp("^[0-9a-f]{40}$"),
      metAt: faker.helpers.arrayElement([faker.date.past().toISOString().slice(0, 19) + "Z", null]),
      name: faker.string.alpha({ length: { min: 10, max: 20 } }),
      openedAt: faker.date.past().toISOString().slice(0, 19) + "Z",
      owed: faker.helpers.arrayElement([
        { bytes: faker.number.int({ min: 0 }), seconds: faker.number.int({ min: 0 }) },
        null,
      ]),
      owes: faker.helpers.arrayElement([
        { bytes: faker.number.int({ min: 0 }), seconds: faker.number.int({ min: 0 }) },
        null,
      ]),
      quietSince: faker.helpers.arrayElement([
        faker.date.past().toISOString().slice(0, 19) + "Z",
        null,
      ]),
      regrabbedAt: faker.helpers.arrayElement([
        faker.date.past().toISOString().slice(0, 19) + "Z",
        null,
      ]),
      rule: faker.helpers.arrayElement([
        {
          clears: faker.helpers.arrayElement(["time", "ratio", "either", "both"] as const),
          ratio: faker.helpers.arrayElement([faker.number.float({ fractionDigits: 2 }), null]),
          seedSeconds: faker.helpers.arrayElement([faker.number.int(), null]),
        },
        null,
      ]),
      state: faker.helpers.arrayElement(["owing", "met", "missed", "released"] as const),
      torrents: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => faker.string.alpha({ length: { min: 10, max: 20 } }),
      ),
    }),
  ),
  ...overrideResponse,
});

export const getPreviewSeedingGoalsMockHandler = (
  overrideResponse?:
    | TrackersGoalsPreview
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<TrackersGoalsPreview> | TrackersGoalsPreview),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/torrents/goals/preview",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getPreviewSeedingGoalsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getListTrackersMockHandler = (
  overrideResponse?:
    | TrackersTrackerList
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<TrackersTrackerList> | TrackersTrackerList),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/trackers",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getListTrackersResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getGetDefaultGoalMockHandler = (
  overrideResponse?:
    | TrackersGoal
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<TrackersGoal> | TrackersGoal),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/trackers/default-goal",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getGetDefaultGoalResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getSetDefaultGoalMockHandler = (
  overrideResponse?:
    | TrackersGoal
    | ((
        info: Parameters<Parameters<typeof http.put>[1]>[0],
      ) => Promise<TrackersGoal> | TrackersGoal),
  options?: RequestHandlerOptions,
) => {
  return http.put(
    "*/api/v1/trackers/default-goal",
    async (info: Parameters<Parameters<typeof http.put>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getSetDefaultGoalResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getGetSeedingSettingsMockHandler = (
  overrideResponse?:
    | TrackersSettings
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<TrackersSettings> | TrackersSettings),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/trackers/settings",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getGetSeedingSettingsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getUpdateSeedingSettingsMockHandler = (
  overrideResponse?:
    | TrackersSettings
    | ((
        info: Parameters<Parameters<typeof http.patch>[1]>[0],
      ) => Promise<TrackersSettings> | TrackersSettings),
  options?: RequestHandlerOptions,
) => {
  return http.patch(
    "*/api/v1/trackers/settings",
    async (info: Parameters<Parameters<typeof http.patch>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getUpdateSeedingSettingsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getRemoveTrackerMockHandler = (
  overrideResponse?:
    | void
    | ((info: Parameters<Parameters<typeof http.delete>[1]>[0]) => Promise<void> | void),
  options?: RequestHandlerOptions,
) => {
  return http.delete(
    "*/api/v1/trackers/:id",
    async (info: Parameters<Parameters<typeof http.delete>[1]>[0]) => {
      if (typeof overrideResponse === "function") {
        await overrideResponse(info);
      }

      return new HttpResponse(null, { status: 204 });
    },
    options,
  );
};

export const getGetTrackerMockHandler = (
  overrideResponse?:
    | TrackersTrackerPage
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<TrackersTrackerPage> | TrackersTrackerPage),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/trackers/:id",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getGetTrackerResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getRenameTrackerMockHandler = (
  overrideResponse?:
    | TrackersTracker
    | ((
        info: Parameters<Parameters<typeof http.patch>[1]>[0],
      ) => Promise<TrackersTracker> | TrackersTracker),
  options?: RequestHandlerOptions,
) => {
  return http.patch(
    "*/api/v1/trackers/:id",
    async (info: Parameters<Parameters<typeof http.patch>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getRenameTrackerResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getClearTrackerGoalMockHandler = (
  overrideResponse?:
    | TrackersTracker
    | ((
        info: Parameters<Parameters<typeof http.delete>[1]>[0],
      ) => Promise<TrackersTracker> | TrackersTracker),
  options?: RequestHandlerOptions,
) => {
  return http.delete(
    "*/api/v1/trackers/:id/goal",
    async (info: Parameters<Parameters<typeof http.delete>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getClearTrackerGoalResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getSetTrackerGoalMockHandler = (
  overrideResponse?:
    | TrackersTracker
    | ((
        info: Parameters<Parameters<typeof http.put>[1]>[0],
      ) => Promise<TrackersTracker> | TrackersTracker),
  options?: RequestHandlerOptions,
) => {
  return http.put(
    "*/api/v1/trackers/:id/goal",
    async (info: Parameters<Parameters<typeof http.put>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getSetTrackerGoalResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getMergeTrackerMockHandler = (
  overrideResponse?:
    | TrackersTracker
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<TrackersTracker> | TrackersTracker),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/trackers/:id/merge",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getMergeTrackerResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getListTrackerRoutesMockHandler = (
  overrideResponse?:
    | TrackersRouteList
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<TrackersRouteList> | TrackersRouteList),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/trackers/:id/routes",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getListTrackerRoutesResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getClearTrackerRouteMockHandler = (
  overrideResponse?:
    | TrackersRouteList
    | ((
        info: Parameters<Parameters<typeof http.delete>[1]>[0],
      ) => Promise<TrackersRouteList> | TrackersRouteList),
  options?: RequestHandlerOptions,
) => {
  return http.delete(
    "*/api/v1/trackers/:id/routes/:nodeId",
    async (info: Parameters<Parameters<typeof http.delete>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getClearTrackerRouteResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getSetTrackerRouteMockHandler = (
  overrideResponse?:
    | TrackersRouteList
    | ((
        info: Parameters<Parameters<typeof http.put>[1]>[0],
      ) => Promise<TrackersRouteList> | TrackersRouteList),
  options?: RequestHandlerOptions,
) => {
  return http.put(
    "*/api/v1/trackers/:id/routes/:nodeId",
    async (info: Parameters<Parameters<typeof http.put>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getSetTrackerRouteResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getClearTrackerRuleMockHandler = (
  overrideResponse?:
    | TrackersTracker
    | ((
        info: Parameters<Parameters<typeof http.delete>[1]>[0],
      ) => Promise<TrackersTracker> | TrackersTracker),
  options?: RequestHandlerOptions,
) => {
  return http.delete(
    "*/api/v1/trackers/:id/rule",
    async (info: Parameters<Parameters<typeof http.delete>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getClearTrackerRuleResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getSetTrackerRuleMockHandler = (
  overrideResponse?:
    | TrackersTracker
    | ((
        info: Parameters<Parameters<typeof http.put>[1]>[0],
      ) => Promise<TrackersTracker> | TrackersTracker),
  options?: RequestHandlerOptions,
) => {
  return http.put(
    "*/api/v1/trackers/:id/rule",
    async (info: Parameters<Parameters<typeof http.put>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getSetTrackerRuleResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getListTrackerWindowsMockHandler = (
  overrideResponse?:
    | TrackersWindowList
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<TrackersWindowList> | TrackersWindowList),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/trackers/:id/windows",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getListTrackerWindowsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};
export const getTrackersMock = () => [
  getPreviewSeedingGoalsMockHandler(),
  getListTrackersMockHandler(),
  getGetDefaultGoalMockHandler(),
  getSetDefaultGoalMockHandler(),
  getGetSeedingSettingsMockHandler(),
  getUpdateSeedingSettingsMockHandler(),
  getRemoveTrackerMockHandler(),
  getGetTrackerMockHandler(),
  getRenameTrackerMockHandler(),
  getClearTrackerGoalMockHandler(),
  getSetTrackerGoalMockHandler(),
  getMergeTrackerMockHandler(),
  getListTrackerRoutesMockHandler(),
  getClearTrackerRouteMockHandler(),
  getSetTrackerRouteMockHandler(),
  getClearTrackerRuleMockHandler(),
  getSetTrackerRuleMockHandler(),
  getListTrackerWindowsMockHandler(),
];
