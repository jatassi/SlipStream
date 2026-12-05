import { faker } from "@faker-js/faker";

import { HttpResponse, http } from "msw";
import type { RequestHandlerOptions } from "msw";

import type {
  HoldersOutputBody,
  KindsOutputBody,
  MappingsOutputBody,
  MediaserversAccessList,
  MediaserversAccountView,
  MediaserversActed,
  MediaserversChanges,
  MediaserversLibraries,
  MediaserversMemberPin,
  MediaserversMemberPinState,
  MediaserversMyAccess,
  MediaserversMyAccessRow,
  MediaserversPlays,
  MediaserversPlexPin,
  MediaserversPlexPinState,
  MediaserversServerView,
  MediaserversSessions,
  MediaserversSettings,
  MediaserversSignedIn,
  MediaserversTested,
  PlaybackReport,
  PlexServersOutputBody,
  ServerUsersOutputBody,
  ServersOutputBody,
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
} from "../../model";

export const getListMyMediaServerAccessResponseMock = (
  overrideResponse: Partial<Extract<MediaserversMyAccess, object>> = {},
): MediaserversMyAccess => ({
  mailSetUp: faker.datatype.boolean(),
  ...(faker.datatype.boolean()
    ? { plex: { username: faker.string.alpha({ length: { min: 10, max: 20 } }) } }
    : {}),
  plexPassLine: faker.datatype.boolean(),
  rows: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    actions: faker.helpers.arrayElements(["check", "anotherPlex", "makeAccount"] as const),
    adminName: faker.string.alpha({ length: { min: 10, max: 20 } }),
    ...(faker.datatype.boolean()
      ? {
          howToWatch: {
            ...(faker.datatype.boolean() ? { address: faker.internet.url() } : {}),
            app: faker.string.alpha({ length: { min: 10, max: 20 } }),
            signInAs: faker.string.alpha({ length: { min: 10, max: 20 } }),
          },
        }
      : {}),
    id: faker.string.uuid(),
    pending: faker.datatype.boolean(),
    server: {
      access: faker.helpers.arrayElement(["plex_tv", "users"] as const),
      label: faker.string.alpha({ length: { min: 10, max: 20 } }),
      name: faker.string.alpha({ length: { min: 10, max: 20 } }),
    },
    state: faker.helpers.arrayElement([
      "offered",
      "waiting",
      "shared",
      "making",
      "active",
    ] as const),
  })),
  ...overrideResponse,
});

export const getStartMemberPlexSignInResponseMock = (
  overrideResponse: Partial<Extract<MediaserversMemberPin, object>> = {},
): MediaserversMemberPin => ({
  authUrl: faker.internet.url(),
  expiresAt: faker.date.past().toISOString().slice(0, 19) + "Z",
  pinId: faker.number.int(),
  ...overrideResponse,
});

export const getGetMemberPlexSignInResponseMock = (
  overrideResponse: Partial<Extract<MediaserversMemberPinState, object>> = {},
): MediaserversMemberPinState => ({
  ...(faker.datatype.boolean()
    ? {
        refusal: faker.helpers.arrayElement([
          "plex_account_taken",
          "plex_account_owner",
          "plex_account_other",
        ] as const),
      }
    : {}),
  state: faker.helpers.arrayElement(["waiting", "expired", "signed_in", "refused"] as const),
  ...overrideResponse,
});

export const getMakeMediaServerAccountResponseMock = (
  overrideResponse: Partial<Extract<MediaserversMyAccessRow, object>> = {},
): MediaserversMyAccessRow => ({
  actions: faker.helpers.arrayElements(["check", "anotherPlex", "makeAccount"] as const),
  adminName: faker.string.alpha({ length: { min: 10, max: 20 } }),
  ...(faker.datatype.boolean()
    ? {
        howToWatch: {
          ...(faker.datatype.boolean() ? { address: faker.internet.url() } : {}),
          app: faker.string.alpha({ length: { min: 10, max: 20 } }),
          signInAs: faker.string.alpha({ length: { min: 10, max: 20 } }),
        },
      }
    : {}),
  id: faker.string.uuid(),
  pending: faker.datatype.boolean(),
  server: {
    access: faker.helpers.arrayElement(["plex_tv", "users"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    name: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  state: faker.helpers.arrayElement(["offered", "waiting", "shared", "making", "active"] as const),
  ...overrideResponse,
});

export const getCheckMyMediaServerAccessResponseMock = (
  overrideResponse: Partial<Extract<MediaserversMyAccessRow, object>> = {},
): MediaserversMyAccessRow => ({
  actions: faker.helpers.arrayElements(["check", "anotherPlex", "makeAccount"] as const),
  adminName: faker.string.alpha({ length: { min: 10, max: 20 } }),
  ...(faker.datatype.boolean()
    ? {
        howToWatch: {
          ...(faker.datatype.boolean() ? { address: faker.internet.url() } : {}),
          app: faker.string.alpha({ length: { min: 10, max: 20 } }),
          signInAs: faker.string.alpha({ length: { min: 10, max: 20 } }),
        },
      }
    : {}),
  id: faker.string.uuid(),
  pending: faker.datatype.boolean(),
  server: {
    access: faker.helpers.arrayElement(["plex_tv", "users"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    name: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  state: faker.helpers.arrayElement(["offered", "waiting", "shared", "making", "active"] as const),
  ...overrideResponse,
});

export const getOfferMediaServerResponseMock = (
  overrideResponse: Partial<Extract<MediaserversActed, object>> = {},
): MediaserversActed => ({
  ...(faker.datatype.boolean()
    ? {
        mail: {
          ...(faker.datatype.boolean()
            ? { detail: faker.string.alpha({ length: { min: 10, max: 20 } }) }
            : {}),
          outcome: faker.helpers.arrayElement(["sent", "failed", "not-set-up"] as const),
        },
      }
    : {}),
  ...(faker.datatype.boolean()
    ? {
        row: {
          actions: faker.helpers.arrayElements([
            "shareFriend",
            "shareHome",
            "markAdded",
            "check",
            "link",
            "offer",
            "retryRemove",
            "remove",
          ] as const),
          changedAt: faker.date.past().toISOString().slice(0, 19) + "Z",
          id: faker.string.uuid(),
          libraries: Array.from(
            { length: faker.number.int({ min: 1, max: 10 }) },
            (_, i) => i + 1,
          ).map(() => faker.string.alpha({ length: { min: 10, max: 20 } })),
          member: {
            ...(faker.datatype.boolean() ? { accountId: faker.string.uuid() } : {}),
            disabled: faker.datatype.boolean(),
            ...(faker.datatype.boolean() ? { email: faker.internet.email() } : {}),
            name: faker.string.alpha({ length: { min: 10, max: 20 } }),
          },
          needsYou: faker.datatype.boolean(),
          ...(faker.datatype.boolean()
            ? {
                plex: {
                  byHand: faker.datatype.boolean(),
                  ...(faker.datatype.boolean() ? { email: faker.internet.email() } : {}),
                  plexHome: faker.datatype.boolean(),
                  ...(faker.datatype.boolean()
                    ? { username: faker.string.alpha({ length: { min: 10, max: 20 } }) }
                    : {}),
                },
              }
            : {}),
          ...(faker.datatype.boolean()
            ? {
                problem: {
                  code: faker.helpers.arrayElement([
                    "plex_refused",
                    "plex_libraries_short",
                    "username_taken",
                    "server_refused",
                    "media_server_unreached",
                    "failed",
                  ] as const),
                  ...(faker.datatype.boolean()
                    ? { detail: faker.string.alpha({ length: { min: 10, max: 20 } }) }
                    : {}),
                },
              }
            : {}),
          server: {
            access: faker.helpers.arrayElement(["plex_tv", "users"] as const),
            id: faker.string.uuid(),
            kind: faker.helpers.arrayElement(["plex", "jellyfin", "emby"] as const),
            name: faker.string.alpha({ length: { min: 10, max: 20 } }),
          },
          state: faker.helpers.arrayElement([
            "offered",
            "waiting",
            "shared",
            "making",
            "active",
            "removing",
            "removed",
          ] as const),
          ...(faker.datatype.boolean()
            ? { user: { username: faker.string.alpha({ length: { min: 10, max: 20 } }) } }
            : {}),
        },
      }
    : {}),
  ...overrideResponse,
});

export const getListMediaServersResponseMock = (
  overrideResponse: Partial<Extract<ServersOutputBody, object>> = {},
): ServersOutputBody => ({
  servers: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      address: faker.string.alpha({ length: { min: 10, max: 20 } }),
      ...(faker.datatype.boolean()
        ? { browserAddress: faker.string.alpha({ length: { min: 10, max: 20 } }) }
        : {}),
      ...(faker.datatype.boolean()
        ? { checkedAt: faker.date.past().toISOString().slice(0, 19) + "Z" }
        : {}),
      contact: faker.helpers.arrayElement([
        "unknown",
        "responding",
        "not_responding",
        "sign_in_refused",
        "other_server",
      ] as const),
      ...(faker.datatype.boolean()
        ? { contactSince: faker.date.past().toISOString().slice(0, 19) + "Z" }
        : {}),
      fallback: faker.helpers.arrayElement(["available", "none", "untested"] as const),
      ...(faker.datatype.boolean()
        ? { fallbackAddress: faker.string.alpha({ length: { min: 10, max: 20 } }) }
        : {}),
      id: faker.string.uuid(),
      identity: faker.string.alpha({ length: { min: 10, max: 20 } }),
      kind: faker.helpers.arrayElement(["plex", "jellyfin", "emby"] as const),
      ...(faker.datatype.boolean()
        ? { lastContactAt: faker.date.past().toISOString().slice(0, 19) + "Z" }
        : {}),
      ...(faker.datatype.boolean()
        ? { lastSendAt: faker.date.past().toISOString().slice(0, 19) + "Z" }
        : {}),
      mappingsNeeded: faker.number.int({ min: 0 }),
      ...(faker.datatype.boolean()
        ? { memberAddress: faker.string.alpha({ length: { min: 10, max: 20 } }) }
        : {}),
      memberCount: faker.number.int({ min: 0 }),
      memberLibraries: Array.from(
        { length: faker.number.int({ min: 1, max: 10 }) },
        (_, i) => i + 1,
      ).map(() => ({
        key: faker.string.alpha({ length: { min: 1, max: 256 } }),
        name: faker.string.alpha({ length: { min: 1, max: 256 } }),
      })),
      membersSee: faker.datatype.boolean(),
      name: faker.string.alpha({ length: { min: 10, max: 20 } }),
      pausesConversions: faker.datatype.boolean(),
      ...(faker.datatype.boolean() ? { plexPass: faker.datatype.boolean() } : {}),
      reachingNode: {
        id: faker.string.uuid(),
        name: faker.string.alpha({ length: { min: 10, max: 20 } }),
      },
      ...(faker.datatype.boolean()
        ? {
            runsOnNode: {
              id: faker.string.uuid(),
              name: faker.string.alpha({ length: { min: 10, max: 20 } }),
            },
          }
        : {}),
      sends: faker.helpers.arrayElement(["ok", "failing"] as const),
      state: {
        level: faker.helpers.arrayElement(["ok", "warn", "fail"] as const),
        words: faker.string.alpha({ length: { min: 10, max: 20 } }),
      },
      ...(faker.datatype.boolean()
        ? {
            unhealthy: {
              reason: faker.helpers.arrayElement([
                "not_responding",
                "sends_failing",
                "sign_in_refused",
                "other_server",
              ] as const),
              since: faker.date.past().toISOString().slice(0, 19) + "Z",
            },
          }
        : {}),
      version: faker.string.alpha({ length: { min: 10, max: 20 } }),
    }),
  ),
  ...overrideResponse,
});

export const getAddMediaServerResponseMock = (
  overrideResponse: Partial<Extract<MediaserversServerView, object>> = {},
): MediaserversServerView => ({
  address: faker.string.alpha({ length: { min: 10, max: 20 } }),
  ...(faker.datatype.boolean()
    ? { browserAddress: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  ...(faker.datatype.boolean()
    ? { checkedAt: faker.date.past().toISOString().slice(0, 19) + "Z" }
    : {}),
  contact: faker.helpers.arrayElement([
    "unknown",
    "responding",
    "not_responding",
    "sign_in_refused",
    "other_server",
  ] as const),
  ...(faker.datatype.boolean()
    ? { contactSince: faker.date.past().toISOString().slice(0, 19) + "Z" }
    : {}),
  fallback: faker.helpers.arrayElement(["available", "none", "untested"] as const),
  ...(faker.datatype.boolean()
    ? { fallbackAddress: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  id: faker.string.uuid(),
  identity: faker.string.alpha({ length: { min: 10, max: 20 } }),
  kind: faker.helpers.arrayElement(["plex", "jellyfin", "emby"] as const),
  ...(faker.datatype.boolean()
    ? { lastContactAt: faker.date.past().toISOString().slice(0, 19) + "Z" }
    : {}),
  ...(faker.datatype.boolean()
    ? { lastSendAt: faker.date.past().toISOString().slice(0, 19) + "Z" }
    : {}),
  mappingsNeeded: faker.number.int({ min: 0 }),
  ...(faker.datatype.boolean()
    ? { memberAddress: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  memberCount: faker.number.int({ min: 0 }),
  memberLibraries: Array.from(
    { length: faker.number.int({ min: 1, max: 10 }) },
    (_, i) => i + 1,
  ).map(() => ({
    key: faker.string.alpha({ length: { min: 1, max: 256 } }),
    name: faker.string.alpha({ length: { min: 1, max: 256 } }),
  })),
  membersSee: faker.datatype.boolean(),
  name: faker.string.alpha({ length: { min: 10, max: 20 } }),
  pausesConversions: faker.datatype.boolean(),
  ...(faker.datatype.boolean() ? { plexPass: faker.datatype.boolean() } : {}),
  reachingNode: {
    id: faker.string.uuid(),
    name: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...(faker.datatype.boolean()
    ? {
        runsOnNode: {
          id: faker.string.uuid(),
          name: faker.string.alpha({ length: { min: 10, max: 20 } }),
        },
      }
    : {}),
  sends: faker.helpers.arrayElement(["ok", "failing"] as const),
  state: {
    level: faker.helpers.arrayElement(["ok", "warn", "fail"] as const),
    words: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...(faker.datatype.boolean()
    ? {
        unhealthy: {
          reason: faker.helpers.arrayElement([
            "not_responding",
            "sends_failing",
            "sign_in_refused",
            "other_server",
          ] as const),
          since: faker.date.past().toISOString().slice(0, 19) + "Z",
        },
      }
    : {}),
  version: faker.string.alpha({ length: { min: 10, max: 20 } }),
  ...overrideResponse,
});

export const getListMediaServerAccessResponseMock = (
  overrideResponse: Partial<Extract<MediaserversAccessList, object>> = {},
): MediaserversAccessList => ({
  offerable: faker.helpers.arrayElement([
    Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
      access: faker.helpers.arrayElement(["plex_tv", "users"] as const),
      id: faker.string.uuid(),
      kind: faker.helpers.arrayElement(["plex", "jellyfin", "emby"] as const),
      name: faker.string.alpha({ length: { min: 10, max: 20 } }),
    })),
    null,
  ]),
  plexHomeUsed: faker.datatype.boolean(),
  plexPass: faker.datatype.boolean(),
  rows: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    actions: faker.helpers.arrayElements([
      "shareFriend",
      "shareHome",
      "markAdded",
      "check",
      "link",
      "offer",
      "retryRemove",
      "remove",
    ] as const),
    changedAt: faker.date.past().toISOString().slice(0, 19) + "Z",
    id: faker.string.uuid(),
    libraries: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
      () => faker.string.alpha({ length: { min: 10, max: 20 } }),
    ),
    member: {
      ...(faker.datatype.boolean() ? { accountId: faker.string.uuid() } : {}),
      disabled: faker.datatype.boolean(),
      ...(faker.datatype.boolean() ? { email: faker.internet.email() } : {}),
      name: faker.string.alpha({ length: { min: 10, max: 20 } }),
    },
    needsYou: faker.datatype.boolean(),
    ...(faker.datatype.boolean()
      ? {
          plex: {
            byHand: faker.datatype.boolean(),
            ...(faker.datatype.boolean() ? { email: faker.internet.email() } : {}),
            plexHome: faker.datatype.boolean(),
            ...(faker.datatype.boolean()
              ? { username: faker.string.alpha({ length: { min: 10, max: 20 } }) }
              : {}),
          },
        }
      : {}),
    ...(faker.datatype.boolean()
      ? {
          problem: {
            code: faker.helpers.arrayElement([
              "plex_refused",
              "plex_libraries_short",
              "username_taken",
              "server_refused",
              "media_server_unreached",
              "failed",
            ] as const),
            ...(faker.datatype.boolean()
              ? { detail: faker.string.alpha({ length: { min: 10, max: 20 } }) }
              : {}),
          },
        }
      : {}),
    server: {
      access: faker.helpers.arrayElement(["plex_tv", "users"] as const),
      id: faker.string.uuid(),
      kind: faker.helpers.arrayElement(["plex", "jellyfin", "emby"] as const),
      name: faker.string.alpha({ length: { min: 10, max: 20 } }),
    },
    state: faker.helpers.arrayElement([
      "offered",
      "waiting",
      "shared",
      "making",
      "active",
      "removing",
      "removed",
    ] as const),
    ...(faker.datatype.boolean()
      ? { user: { username: faker.string.alpha({ length: { min: 10, max: 20 } }) } }
      : {}),
  })),
  ...overrideResponse,
});

export const getRemoveMediaServerAccessResponseMock = (
  overrideResponse: Partial<Extract<MediaserversActed, object>> = {},
): MediaserversActed => ({
  ...(faker.datatype.boolean()
    ? {
        mail: {
          ...(faker.datatype.boolean()
            ? { detail: faker.string.alpha({ length: { min: 10, max: 20 } }) }
            : {}),
          outcome: faker.helpers.arrayElement(["sent", "failed", "not-set-up"] as const),
        },
      }
    : {}),
  ...(faker.datatype.boolean()
    ? {
        row: {
          actions: faker.helpers.arrayElements([
            "shareFriend",
            "shareHome",
            "markAdded",
            "check",
            "link",
            "offer",
            "retryRemove",
            "remove",
          ] as const),
          changedAt: faker.date.past().toISOString().slice(0, 19) + "Z",
          id: faker.string.uuid(),
          libraries: Array.from(
            { length: faker.number.int({ min: 1, max: 10 }) },
            (_, i) => i + 1,
          ).map(() => faker.string.alpha({ length: { min: 10, max: 20 } })),
          member: {
            ...(faker.datatype.boolean() ? { accountId: faker.string.uuid() } : {}),
            disabled: faker.datatype.boolean(),
            ...(faker.datatype.boolean() ? { email: faker.internet.email() } : {}),
            name: faker.string.alpha({ length: { min: 10, max: 20 } }),
          },
          needsYou: faker.datatype.boolean(),
          ...(faker.datatype.boolean()
            ? {
                plex: {
                  byHand: faker.datatype.boolean(),
                  ...(faker.datatype.boolean() ? { email: faker.internet.email() } : {}),
                  plexHome: faker.datatype.boolean(),
                  ...(faker.datatype.boolean()
                    ? { username: faker.string.alpha({ length: { min: 10, max: 20 } }) }
                    : {}),
                },
              }
            : {}),
          ...(faker.datatype.boolean()
            ? {
                problem: {
                  code: faker.helpers.arrayElement([
                    "plex_refused",
                    "plex_libraries_short",
                    "username_taken",
                    "server_refused",
                    "media_server_unreached",
                    "failed",
                  ] as const),
                  ...(faker.datatype.boolean()
                    ? { detail: faker.string.alpha({ length: { min: 10, max: 20 } }) }
                    : {}),
                },
              }
            : {}),
          server: {
            access: faker.helpers.arrayElement(["plex_tv", "users"] as const),
            id: faker.string.uuid(),
            kind: faker.helpers.arrayElement(["plex", "jellyfin", "emby"] as const),
            name: faker.string.alpha({ length: { min: 10, max: 20 } }),
          },
          state: faker.helpers.arrayElement([
            "offered",
            "waiting",
            "shared",
            "making",
            "active",
            "removing",
            "removed",
          ] as const),
          ...(faker.datatype.boolean()
            ? { user: { username: faker.string.alpha({ length: { min: 10, max: 20 } }) } }
            : {}),
        },
      }
    : {}),
  ...overrideResponse,
});

export const getCheckMediaServerAccessResponseMock = (
  overrideResponse: Partial<Extract<MediaserversActed, object>> = {},
): MediaserversActed => ({
  ...(faker.datatype.boolean()
    ? {
        mail: {
          ...(faker.datatype.boolean()
            ? { detail: faker.string.alpha({ length: { min: 10, max: 20 } }) }
            : {}),
          outcome: faker.helpers.arrayElement(["sent", "failed", "not-set-up"] as const),
        },
      }
    : {}),
  ...(faker.datatype.boolean()
    ? {
        row: {
          actions: faker.helpers.arrayElements([
            "shareFriend",
            "shareHome",
            "markAdded",
            "check",
            "link",
            "offer",
            "retryRemove",
            "remove",
          ] as const),
          changedAt: faker.date.past().toISOString().slice(0, 19) + "Z",
          id: faker.string.uuid(),
          libraries: Array.from(
            { length: faker.number.int({ min: 1, max: 10 }) },
            (_, i) => i + 1,
          ).map(() => faker.string.alpha({ length: { min: 10, max: 20 } })),
          member: {
            ...(faker.datatype.boolean() ? { accountId: faker.string.uuid() } : {}),
            disabled: faker.datatype.boolean(),
            ...(faker.datatype.boolean() ? { email: faker.internet.email() } : {}),
            name: faker.string.alpha({ length: { min: 10, max: 20 } }),
          },
          needsYou: faker.datatype.boolean(),
          ...(faker.datatype.boolean()
            ? {
                plex: {
                  byHand: faker.datatype.boolean(),
                  ...(faker.datatype.boolean() ? { email: faker.internet.email() } : {}),
                  plexHome: faker.datatype.boolean(),
                  ...(faker.datatype.boolean()
                    ? { username: faker.string.alpha({ length: { min: 10, max: 20 } }) }
                    : {}),
                },
              }
            : {}),
          ...(faker.datatype.boolean()
            ? {
                problem: {
                  code: faker.helpers.arrayElement([
                    "plex_refused",
                    "plex_libraries_short",
                    "username_taken",
                    "server_refused",
                    "media_server_unreached",
                    "failed",
                  ] as const),
                  ...(faker.datatype.boolean()
                    ? { detail: faker.string.alpha({ length: { min: 10, max: 20 } }) }
                    : {}),
                },
              }
            : {}),
          server: {
            access: faker.helpers.arrayElement(["plex_tv", "users"] as const),
            id: faker.string.uuid(),
            kind: faker.helpers.arrayElement(["plex", "jellyfin", "emby"] as const),
            name: faker.string.alpha({ length: { min: 10, max: 20 } }),
          },
          state: faker.helpers.arrayElement([
            "offered",
            "waiting",
            "shared",
            "making",
            "active",
            "removing",
            "removed",
          ] as const),
          ...(faker.datatype.boolean()
            ? { user: { username: faker.string.alpha({ length: { min: 10, max: 20 } }) } }
            : {}),
        },
      }
    : {}),
  ...overrideResponse,
});

export const getLinkMediaServerUserResponseMock = (
  overrideResponse: Partial<Extract<MediaserversActed, object>> = {},
): MediaserversActed => ({
  ...(faker.datatype.boolean()
    ? {
        mail: {
          ...(faker.datatype.boolean()
            ? { detail: faker.string.alpha({ length: { min: 10, max: 20 } }) }
            : {}),
          outcome: faker.helpers.arrayElement(["sent", "failed", "not-set-up"] as const),
        },
      }
    : {}),
  ...(faker.datatype.boolean()
    ? {
        row: {
          actions: faker.helpers.arrayElements([
            "shareFriend",
            "shareHome",
            "markAdded",
            "check",
            "link",
            "offer",
            "retryRemove",
            "remove",
          ] as const),
          changedAt: faker.date.past().toISOString().slice(0, 19) + "Z",
          id: faker.string.uuid(),
          libraries: Array.from(
            { length: faker.number.int({ min: 1, max: 10 }) },
            (_, i) => i + 1,
          ).map(() => faker.string.alpha({ length: { min: 10, max: 20 } })),
          member: {
            ...(faker.datatype.boolean() ? { accountId: faker.string.uuid() } : {}),
            disabled: faker.datatype.boolean(),
            ...(faker.datatype.boolean() ? { email: faker.internet.email() } : {}),
            name: faker.string.alpha({ length: { min: 10, max: 20 } }),
          },
          needsYou: faker.datatype.boolean(),
          ...(faker.datatype.boolean()
            ? {
                plex: {
                  byHand: faker.datatype.boolean(),
                  ...(faker.datatype.boolean() ? { email: faker.internet.email() } : {}),
                  plexHome: faker.datatype.boolean(),
                  ...(faker.datatype.boolean()
                    ? { username: faker.string.alpha({ length: { min: 10, max: 20 } }) }
                    : {}),
                },
              }
            : {}),
          ...(faker.datatype.boolean()
            ? {
                problem: {
                  code: faker.helpers.arrayElement([
                    "plex_refused",
                    "plex_libraries_short",
                    "username_taken",
                    "server_refused",
                    "media_server_unreached",
                    "failed",
                  ] as const),
                  ...(faker.datatype.boolean()
                    ? { detail: faker.string.alpha({ length: { min: 10, max: 20 } }) }
                    : {}),
                },
              }
            : {}),
          server: {
            access: faker.helpers.arrayElement(["plex_tv", "users"] as const),
            id: faker.string.uuid(),
            kind: faker.helpers.arrayElement(["plex", "jellyfin", "emby"] as const),
            name: faker.string.alpha({ length: { min: 10, max: 20 } }),
          },
          state: faker.helpers.arrayElement([
            "offered",
            "waiting",
            "shared",
            "making",
            "active",
            "removing",
            "removed",
          ] as const),
          ...(faker.datatype.boolean()
            ? { user: { username: faker.string.alpha({ length: { min: 10, max: 20 } }) } }
            : {}),
        },
      }
    : {}),
  ...overrideResponse,
});

export const getMarkMediaServerAccessAddedResponseMock = (
  overrideResponse: Partial<Extract<MediaserversActed, object>> = {},
): MediaserversActed => ({
  ...(faker.datatype.boolean()
    ? {
        mail: {
          ...(faker.datatype.boolean()
            ? { detail: faker.string.alpha({ length: { min: 10, max: 20 } }) }
            : {}),
          outcome: faker.helpers.arrayElement(["sent", "failed", "not-set-up"] as const),
        },
      }
    : {}),
  ...(faker.datatype.boolean()
    ? {
        row: {
          actions: faker.helpers.arrayElements([
            "shareFriend",
            "shareHome",
            "markAdded",
            "check",
            "link",
            "offer",
            "retryRemove",
            "remove",
          ] as const),
          changedAt: faker.date.past().toISOString().slice(0, 19) + "Z",
          id: faker.string.uuid(),
          libraries: Array.from(
            { length: faker.number.int({ min: 1, max: 10 }) },
            (_, i) => i + 1,
          ).map(() => faker.string.alpha({ length: { min: 10, max: 20 } })),
          member: {
            ...(faker.datatype.boolean() ? { accountId: faker.string.uuid() } : {}),
            disabled: faker.datatype.boolean(),
            ...(faker.datatype.boolean() ? { email: faker.internet.email() } : {}),
            name: faker.string.alpha({ length: { min: 10, max: 20 } }),
          },
          needsYou: faker.datatype.boolean(),
          ...(faker.datatype.boolean()
            ? {
                plex: {
                  byHand: faker.datatype.boolean(),
                  ...(faker.datatype.boolean() ? { email: faker.internet.email() } : {}),
                  plexHome: faker.datatype.boolean(),
                  ...(faker.datatype.boolean()
                    ? { username: faker.string.alpha({ length: { min: 10, max: 20 } }) }
                    : {}),
                },
              }
            : {}),
          ...(faker.datatype.boolean()
            ? {
                problem: {
                  code: faker.helpers.arrayElement([
                    "plex_refused",
                    "plex_libraries_short",
                    "username_taken",
                    "server_refused",
                    "media_server_unreached",
                    "failed",
                  ] as const),
                  ...(faker.datatype.boolean()
                    ? { detail: faker.string.alpha({ length: { min: 10, max: 20 } }) }
                    : {}),
                },
              }
            : {}),
          server: {
            access: faker.helpers.arrayElement(["plex_tv", "users"] as const),
            id: faker.string.uuid(),
            kind: faker.helpers.arrayElement(["plex", "jellyfin", "emby"] as const),
            name: faker.string.alpha({ length: { min: 10, max: 20 } }),
          },
          state: faker.helpers.arrayElement([
            "offered",
            "waiting",
            "shared",
            "making",
            "active",
            "removing",
            "removed",
          ] as const),
          ...(faker.datatype.boolean()
            ? { user: { username: faker.string.alpha({ length: { min: 10, max: 20 } }) } }
            : {}),
        },
      }
    : {}),
  ...overrideResponse,
});

export const getShareMediaServerAccessResponseMock = (
  overrideResponse: Partial<Extract<MediaserversActed, object>> = {},
): MediaserversActed => ({
  ...(faker.datatype.boolean()
    ? {
        mail: {
          ...(faker.datatype.boolean()
            ? { detail: faker.string.alpha({ length: { min: 10, max: 20 } }) }
            : {}),
          outcome: faker.helpers.arrayElement(["sent", "failed", "not-set-up"] as const),
        },
      }
    : {}),
  ...(faker.datatype.boolean()
    ? {
        row: {
          actions: faker.helpers.arrayElements([
            "shareFriend",
            "shareHome",
            "markAdded",
            "check",
            "link",
            "offer",
            "retryRemove",
            "remove",
          ] as const),
          changedAt: faker.date.past().toISOString().slice(0, 19) + "Z",
          id: faker.string.uuid(),
          libraries: Array.from(
            { length: faker.number.int({ min: 1, max: 10 }) },
            (_, i) => i + 1,
          ).map(() => faker.string.alpha({ length: { min: 10, max: 20 } })),
          member: {
            ...(faker.datatype.boolean() ? { accountId: faker.string.uuid() } : {}),
            disabled: faker.datatype.boolean(),
            ...(faker.datatype.boolean() ? { email: faker.internet.email() } : {}),
            name: faker.string.alpha({ length: { min: 10, max: 20 } }),
          },
          needsYou: faker.datatype.boolean(),
          ...(faker.datatype.boolean()
            ? {
                plex: {
                  byHand: faker.datatype.boolean(),
                  ...(faker.datatype.boolean() ? { email: faker.internet.email() } : {}),
                  plexHome: faker.datatype.boolean(),
                  ...(faker.datatype.boolean()
                    ? { username: faker.string.alpha({ length: { min: 10, max: 20 } }) }
                    : {}),
                },
              }
            : {}),
          ...(faker.datatype.boolean()
            ? {
                problem: {
                  code: faker.helpers.arrayElement([
                    "plex_refused",
                    "plex_libraries_short",
                    "username_taken",
                    "server_refused",
                    "media_server_unreached",
                    "failed",
                  ] as const),
                  ...(faker.datatype.boolean()
                    ? { detail: faker.string.alpha({ length: { min: 10, max: 20 } }) }
                    : {}),
                },
              }
            : {}),
          server: {
            access: faker.helpers.arrayElement(["plex_tv", "users"] as const),
            id: faker.string.uuid(),
            kind: faker.helpers.arrayElement(["plex", "jellyfin", "emby"] as const),
            name: faker.string.alpha({ length: { min: 10, max: 20 } }),
          },
          state: faker.helpers.arrayElement([
            "offered",
            "waiting",
            "shared",
            "making",
            "active",
            "removing",
            "removed",
          ] as const),
          ...(faker.datatype.boolean()
            ? { user: { username: faker.string.alpha({ length: { min: 10, max: 20 } }) } }
            : {}),
        },
      }
    : {}),
  ...overrideResponse,
});

export const getListMediaServerKindsResponseMock = (
  overrideResponse: Partial<Extract<KindsOutputBody, object>> = {},
): KindsOutputBody => ({
  kinds: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    browser: faker.datatype.boolean(),
    floor: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["plex", "jellyfin", "emby"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    signIn: faker.helpers.arrayElement(["plex_pin", "api_key_or_admin"] as const),
  })),
  ...overrideResponse,
});

export const getGetPlexAccountResponseMock = (
  overrideResponse: Partial<Extract<MediaserversAccountView, object>> = {},
): MediaserversAccountView => ({
  expiresAt: faker.date.past().toISOString().slice(0, 19) + "Z",
  name: faker.string.alpha({ length: { min: 10, max: 20 } }),
  plexPass: faker.datatype.boolean(),
  refused: faker.datatype.boolean(),
  ...(faker.datatype.boolean()
    ? { renewedAt: faker.date.past().toISOString().slice(0, 19) + "Z" }
    : {}),
  signedInAt: faker.date.past().toISOString().slice(0, 19) + "Z",
  ...overrideResponse,
});

export const getStartPlexSignInResponseMock = (
  overrideResponse: Partial<Extract<MediaserversPlexPin, object>> = {},
): MediaserversPlexPin => ({
  authUrl: faker.internet.url(),
  expiresAt: faker.date.past().toISOString().slice(0, 19) + "Z",
  pinId: faker.number.int(),
  ...overrideResponse,
});

export const getGetPlexSignInResponseMock = (
  overrideResponse: Partial<Extract<MediaserversPlexPinState, object>> = {},
): MediaserversPlexPinState => ({
  state: faker.helpers.arrayElement(["waiting", "expired", "signed_in", "other_account"] as const),
  ...overrideResponse,
});

export const getReplacePlexAccountResponseMock = (
  overrideResponse: Partial<Extract<MediaserversAccountView, object>> = {},
): MediaserversAccountView => ({
  expiresAt: faker.date.past().toISOString().slice(0, 19) + "Z",
  name: faker.string.alpha({ length: { min: 10, max: 20 } }),
  plexPass: faker.datatype.boolean(),
  refused: faker.datatype.boolean(),
  ...(faker.datatype.boolean()
    ? { renewedAt: faker.date.past().toISOString().slice(0, 19) + "Z" }
    : {}),
  signedInAt: faker.date.past().toISOString().slice(0, 19) + "Z",
  ...overrideResponse,
});

export const getListPlexServersResponseMock = (
  overrideResponse: Partial<Extract<PlexServersOutputBody, object>> = {},
): PlexServersOutputBody => ({
  servers: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      connections: Array.from(
        { length: faker.number.int({ min: 1, max: 10 }) },
        (_, i) => i + 1,
      ).map(() => ({
        https: faker.datatype.boolean(),
        local: faker.datatype.boolean(),
        reachedFrom: Array.from(
          { length: faker.number.int({ min: 1, max: 10 }) },
          (_, i) => i + 1,
        ).map(() => ({ nodeId: faker.string.uuid(), ok: faker.datatype.boolean() })),
        uri: faker.internet.url(),
      })),
      machineIdentifier: faker.string.alpha({ length: { min: 10, max: 20 } }),
      name: faker.string.alpha({ length: { min: 10, max: 20 } }),
      suggestedReaching: {
        id: faker.string.uuid(),
        name: faker.string.alpha({ length: { min: 10, max: 20 } }),
      },
      ...(faker.datatype.boolean()
        ? {
            suggestedRunsOn: {
              id: faker.string.uuid(),
              name: faker.string.alpha({ length: { min: 10, max: 20 } }),
            },
          }
        : {}),
      version: faker.string.alpha({ length: { min: 10, max: 20 } }),
    }),
  ),
  ...overrideResponse,
});

export const getGetMediaServerSettingsResponseSettingDurationFieldMock = (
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

export const getGetMediaServerSettingsResponseSettingCountFieldMock = (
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

export const getGetMediaServerSettingsResponseSettingChoiceFieldMock = (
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

export const getGetMediaServerSettingsResponseSettingWindowFieldMock = (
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

export const getGetMediaServerSettingsResponseSettingListenFieldMock = (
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

export const getGetMediaServerSettingsResponseSettingSwitchFieldMock = (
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

export const getGetMediaServerSettingsResponseSettingRateFieldMock = (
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

export const getGetMediaServerSettingsResponseSettingAddressFieldMock = (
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

export const getGetMediaServerSettingsResponseSettingFolderFieldMock = (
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

export const getGetMediaServerSettingsResponseSettingFileFieldMock = (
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

export const getGetMediaServerSettingsResponseSettingSpaceFieldMock = (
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

export const getGetMediaServerSettingsResponseSettingTemplateFieldMock = (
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

export const getGetMediaServerSettingsResponseSettingListFieldMock = (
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

export const getGetMediaServerSettingsResponseSettingSizeFieldMock = (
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

export const getGetMediaServerSettingsResponseSettingIPFieldMock = (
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

export const getGetMediaServerSettingsResponseSettingLimitFieldMock = (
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

export const getGetMediaServerSettingsResponseSettingZoneFieldMock = (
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

export const getGetMediaServerSettingsResponseMock = (
  overrideResponse: Partial<Extract<MediaserversSettings, object>> = {},
): MediaserversSettings => ({
  settings: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.helpers.arrayElement([
      { ...getGetMediaServerSettingsResponseSettingDurationFieldMock() },
      { ...getGetMediaServerSettingsResponseSettingCountFieldMock() },
      { ...getGetMediaServerSettingsResponseSettingChoiceFieldMock() },
      { ...getGetMediaServerSettingsResponseSettingWindowFieldMock() },
      { ...getGetMediaServerSettingsResponseSettingListenFieldMock() },
      { ...getGetMediaServerSettingsResponseSettingSwitchFieldMock() },
      { ...getGetMediaServerSettingsResponseSettingRateFieldMock() },
      { ...getGetMediaServerSettingsResponseSettingAddressFieldMock() },
      { ...getGetMediaServerSettingsResponseSettingFolderFieldMock() },
      { ...getGetMediaServerSettingsResponseSettingFileFieldMock() },
      { ...getGetMediaServerSettingsResponseSettingSpaceFieldMock() },
      { ...getGetMediaServerSettingsResponseSettingTemplateFieldMock() },
      { ...getGetMediaServerSettingsResponseSettingListFieldMock() },
      { ...getGetMediaServerSettingsResponseSettingSizeFieldMock() },
      { ...getGetMediaServerSettingsResponseSettingIPFieldMock() },
      { ...getGetMediaServerSettingsResponseSettingLimitFieldMock() },
      { ...getGetMediaServerSettingsResponseSettingZoneFieldMock() },
    ]),
  ),
  ...overrideResponse,
});

export const getUpdateMediaServerSettingsResponseSettingDurationFieldMock = (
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

export const getUpdateMediaServerSettingsResponseSettingCountFieldMock = (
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

export const getUpdateMediaServerSettingsResponseSettingChoiceFieldMock = (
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

export const getUpdateMediaServerSettingsResponseSettingWindowFieldMock = (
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

export const getUpdateMediaServerSettingsResponseSettingListenFieldMock = (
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

export const getUpdateMediaServerSettingsResponseSettingSwitchFieldMock = (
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

export const getUpdateMediaServerSettingsResponseSettingRateFieldMock = (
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

export const getUpdateMediaServerSettingsResponseSettingAddressFieldMock = (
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

export const getUpdateMediaServerSettingsResponseSettingFolderFieldMock = (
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

export const getUpdateMediaServerSettingsResponseSettingFileFieldMock = (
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

export const getUpdateMediaServerSettingsResponseSettingSpaceFieldMock = (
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

export const getUpdateMediaServerSettingsResponseSettingTemplateFieldMock = (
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

export const getUpdateMediaServerSettingsResponseSettingListFieldMock = (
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

export const getUpdateMediaServerSettingsResponseSettingSizeFieldMock = (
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

export const getUpdateMediaServerSettingsResponseSettingIPFieldMock = (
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

export const getUpdateMediaServerSettingsResponseSettingLimitFieldMock = (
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

export const getUpdateMediaServerSettingsResponseSettingZoneFieldMock = (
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

export const getUpdateMediaServerSettingsResponseMock = (
  overrideResponse: Partial<Extract<MediaserversSettings, object>> = {},
): MediaserversSettings => ({
  settings: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.helpers.arrayElement([
      { ...getUpdateMediaServerSettingsResponseSettingDurationFieldMock() },
      { ...getUpdateMediaServerSettingsResponseSettingCountFieldMock() },
      { ...getUpdateMediaServerSettingsResponseSettingChoiceFieldMock() },
      { ...getUpdateMediaServerSettingsResponseSettingWindowFieldMock() },
      { ...getUpdateMediaServerSettingsResponseSettingListenFieldMock() },
      { ...getUpdateMediaServerSettingsResponseSettingSwitchFieldMock() },
      { ...getUpdateMediaServerSettingsResponseSettingRateFieldMock() },
      { ...getUpdateMediaServerSettingsResponseSettingAddressFieldMock() },
      { ...getUpdateMediaServerSettingsResponseSettingFolderFieldMock() },
      { ...getUpdateMediaServerSettingsResponseSettingFileFieldMock() },
      { ...getUpdateMediaServerSettingsResponseSettingSpaceFieldMock() },
      { ...getUpdateMediaServerSettingsResponseSettingTemplateFieldMock() },
      { ...getUpdateMediaServerSettingsResponseSettingListFieldMock() },
      { ...getUpdateMediaServerSettingsResponseSettingSizeFieldMock() },
      { ...getUpdateMediaServerSettingsResponseSettingIPFieldMock() },
      { ...getUpdateMediaServerSettingsResponseSettingLimitFieldMock() },
      { ...getUpdateMediaServerSettingsResponseSettingZoneFieldMock() },
    ]),
  ),
  ...overrideResponse,
});

export const getSignInToMediaServerResponseMock = (
  overrideResponse: Partial<Extract<MediaserversSignedIn, object>> = {},
): MediaserversSignedIn => ({
  apiKey: faker.string.alpha({ length: { min: 10, max: 20 } }),
  deviceId: faker.string.alpha({ length: { min: 10, max: 20 } }),
  ...overrideResponse,
});

export const getGetMediaServerResponseMock = (
  overrideResponse: Partial<Extract<MediaserversServerView, object>> = {},
): MediaserversServerView => ({
  address: faker.string.alpha({ length: { min: 10, max: 20 } }),
  ...(faker.datatype.boolean()
    ? { browserAddress: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  ...(faker.datatype.boolean()
    ? { checkedAt: faker.date.past().toISOString().slice(0, 19) + "Z" }
    : {}),
  contact: faker.helpers.arrayElement([
    "unknown",
    "responding",
    "not_responding",
    "sign_in_refused",
    "other_server",
  ] as const),
  ...(faker.datatype.boolean()
    ? { contactSince: faker.date.past().toISOString().slice(0, 19) + "Z" }
    : {}),
  fallback: faker.helpers.arrayElement(["available", "none", "untested"] as const),
  ...(faker.datatype.boolean()
    ? { fallbackAddress: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  id: faker.string.uuid(),
  identity: faker.string.alpha({ length: { min: 10, max: 20 } }),
  kind: faker.helpers.arrayElement(["plex", "jellyfin", "emby"] as const),
  ...(faker.datatype.boolean()
    ? { lastContactAt: faker.date.past().toISOString().slice(0, 19) + "Z" }
    : {}),
  ...(faker.datatype.boolean()
    ? { lastSendAt: faker.date.past().toISOString().slice(0, 19) + "Z" }
    : {}),
  mappingsNeeded: faker.number.int({ min: 0 }),
  ...(faker.datatype.boolean()
    ? { memberAddress: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  memberCount: faker.number.int({ min: 0 }),
  memberLibraries: Array.from(
    { length: faker.number.int({ min: 1, max: 10 }) },
    (_, i) => i + 1,
  ).map(() => ({
    key: faker.string.alpha({ length: { min: 1, max: 256 } }),
    name: faker.string.alpha({ length: { min: 1, max: 256 } }),
  })),
  membersSee: faker.datatype.boolean(),
  name: faker.string.alpha({ length: { min: 10, max: 20 } }),
  pausesConversions: faker.datatype.boolean(),
  ...(faker.datatype.boolean() ? { plexPass: faker.datatype.boolean() } : {}),
  reachingNode: {
    id: faker.string.uuid(),
    name: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...(faker.datatype.boolean()
    ? {
        runsOnNode: {
          id: faker.string.uuid(),
          name: faker.string.alpha({ length: { min: 10, max: 20 } }),
        },
      }
    : {}),
  sends: faker.helpers.arrayElement(["ok", "failing"] as const),
  state: {
    level: faker.helpers.arrayElement(["ok", "warn", "fail"] as const),
    words: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...(faker.datatype.boolean()
    ? {
        unhealthy: {
          reason: faker.helpers.arrayElement([
            "not_responding",
            "sends_failing",
            "sign_in_refused",
            "other_server",
          ] as const),
          since: faker.date.past().toISOString().slice(0, 19) + "Z",
        },
      }
    : {}),
  version: faker.string.alpha({ length: { min: 10, max: 20 } }),
  ...overrideResponse,
});

export const getUpdateMediaServerResponseMock = (
  overrideResponse: Partial<Extract<MediaserversServerView, object>> = {},
): MediaserversServerView => ({
  address: faker.string.alpha({ length: { min: 10, max: 20 } }),
  ...(faker.datatype.boolean()
    ? { browserAddress: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  ...(faker.datatype.boolean()
    ? { checkedAt: faker.date.past().toISOString().slice(0, 19) + "Z" }
    : {}),
  contact: faker.helpers.arrayElement([
    "unknown",
    "responding",
    "not_responding",
    "sign_in_refused",
    "other_server",
  ] as const),
  ...(faker.datatype.boolean()
    ? { contactSince: faker.date.past().toISOString().slice(0, 19) + "Z" }
    : {}),
  fallback: faker.helpers.arrayElement(["available", "none", "untested"] as const),
  ...(faker.datatype.boolean()
    ? { fallbackAddress: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  id: faker.string.uuid(),
  identity: faker.string.alpha({ length: { min: 10, max: 20 } }),
  kind: faker.helpers.arrayElement(["plex", "jellyfin", "emby"] as const),
  ...(faker.datatype.boolean()
    ? { lastContactAt: faker.date.past().toISOString().slice(0, 19) + "Z" }
    : {}),
  ...(faker.datatype.boolean()
    ? { lastSendAt: faker.date.past().toISOString().slice(0, 19) + "Z" }
    : {}),
  mappingsNeeded: faker.number.int({ min: 0 }),
  ...(faker.datatype.boolean()
    ? { memberAddress: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  memberCount: faker.number.int({ min: 0 }),
  memberLibraries: Array.from(
    { length: faker.number.int({ min: 1, max: 10 }) },
    (_, i) => i + 1,
  ).map(() => ({
    key: faker.string.alpha({ length: { min: 1, max: 256 } }),
    name: faker.string.alpha({ length: { min: 1, max: 256 } }),
  })),
  membersSee: faker.datatype.boolean(),
  name: faker.string.alpha({ length: { min: 10, max: 20 } }),
  pausesConversions: faker.datatype.boolean(),
  ...(faker.datatype.boolean() ? { plexPass: faker.datatype.boolean() } : {}),
  reachingNode: {
    id: faker.string.uuid(),
    name: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...(faker.datatype.boolean()
    ? {
        runsOnNode: {
          id: faker.string.uuid(),
          name: faker.string.alpha({ length: { min: 10, max: 20 } }),
        },
      }
    : {}),
  sends: faker.helpers.arrayElement(["ok", "failing"] as const),
  state: {
    level: faker.helpers.arrayElement(["ok", "warn", "fail"] as const),
    words: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...(faker.datatype.boolean()
    ? {
        unhealthy: {
          reason: faker.helpers.arrayElement([
            "not_responding",
            "sends_failing",
            "sign_in_refused",
            "other_server",
          ] as const),
          since: faker.date.past().toISOString().slice(0, 19) + "Z",
        },
      }
    : {}),
  version: faker.string.alpha({ length: { min: 10, max: 20 } }),
  ...overrideResponse,
});

export const getListMediaServerChangesResponseMock = (
  overrideResponse: Partial<Extract<MediaserversChanges, object>> = {},
): MediaserversChanges => ({
  changes: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      attempts: faker.number.int({ min: 0 }),
      createdAt: faker.date.past().toISOString().slice(0, 19) + "Z",
      ...(faker.datatype.boolean()
        ? { fromPath: faker.string.alpha({ length: { min: 10, max: 20 } }) }
        : {}),
      id: faker.string.uuid(),
      kind: faker.helpers.arrayElement([
        "added",
        "replaced",
        "removed",
        "moved",
        "sidecar_added",
        "sidecar_replaced",
        "sidecar_removed",
        "library",
      ] as const),
      lost: faker.helpers.arrayElements([
        "watch_state",
        "play_count",
        "last_played",
        "rating",
        "collections",
      ] as const),
      path: faker.string.alpha({ length: { min: 10, max: 20 } }),
      ...(faker.datatype.boolean()
        ? {
            problem: {
              ...(faker.datatype.boolean()
                ? { detail: faker.string.alpha({ length: { min: 10, max: 20 } }) }
                : {}),
              reason: faker.helpers.arrayElement([
                "unreachable",
                "refused",
                "other_server",
                "unsupported",
                "failed",
              ] as const),
            },
          }
        : {}),
      ...(faker.datatype.boolean()
        ? { result: faker.helpers.arrayElement(["accepted", "covered", "converted"] as const) }
        : {}),
      ...(faker.datatype.boolean()
        ? { sentAt: faker.date.past().toISOString().slice(0, 19) + "Z" }
        : {}),
      state: faker.helpers.arrayElement(["prepared", "due", "sending", "sent"] as const),
      step: faker.helpers.arrayElement([
        "none",
        "snapshotted",
        "scanned",
        "source_scanned",
        "confirmed",
        "idle",
        "reported",
        "settled",
        "old_removed",
        "new_added",
        "new_found",
        "restored",
      ] as const),
      words: faker.string.alpha({ length: { min: 10, max: 20 } }),
    }),
  ),
  failing: faker.number.int({ min: 0 }),
  ...(faker.datatype.boolean()
    ? { next: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  waiting: faker.number.int({ min: 0 }),
  ...overrideResponse,
});

export const getConfirmMediaServerIdentityResponseMock = (
  overrideResponse: Partial<Extract<MediaserversServerView, object>> = {},
): MediaserversServerView => ({
  address: faker.string.alpha({ length: { min: 10, max: 20 } }),
  ...(faker.datatype.boolean()
    ? { browserAddress: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  ...(faker.datatype.boolean()
    ? { checkedAt: faker.date.past().toISOString().slice(0, 19) + "Z" }
    : {}),
  contact: faker.helpers.arrayElement([
    "unknown",
    "responding",
    "not_responding",
    "sign_in_refused",
    "other_server",
  ] as const),
  ...(faker.datatype.boolean()
    ? { contactSince: faker.date.past().toISOString().slice(0, 19) + "Z" }
    : {}),
  fallback: faker.helpers.arrayElement(["available", "none", "untested"] as const),
  ...(faker.datatype.boolean()
    ? { fallbackAddress: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  id: faker.string.uuid(),
  identity: faker.string.alpha({ length: { min: 10, max: 20 } }),
  kind: faker.helpers.arrayElement(["plex", "jellyfin", "emby"] as const),
  ...(faker.datatype.boolean()
    ? { lastContactAt: faker.date.past().toISOString().slice(0, 19) + "Z" }
    : {}),
  ...(faker.datatype.boolean()
    ? { lastSendAt: faker.date.past().toISOString().slice(0, 19) + "Z" }
    : {}),
  mappingsNeeded: faker.number.int({ min: 0 }),
  ...(faker.datatype.boolean()
    ? { memberAddress: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  memberCount: faker.number.int({ min: 0 }),
  memberLibraries: Array.from(
    { length: faker.number.int({ min: 1, max: 10 }) },
    (_, i) => i + 1,
  ).map(() => ({
    key: faker.string.alpha({ length: { min: 1, max: 256 } }),
    name: faker.string.alpha({ length: { min: 1, max: 256 } }),
  })),
  membersSee: faker.datatype.boolean(),
  name: faker.string.alpha({ length: { min: 10, max: 20 } }),
  pausesConversions: faker.datatype.boolean(),
  ...(faker.datatype.boolean() ? { plexPass: faker.datatype.boolean() } : {}),
  reachingNode: {
    id: faker.string.uuid(),
    name: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...(faker.datatype.boolean()
    ? {
        runsOnNode: {
          id: faker.string.uuid(),
          name: faker.string.alpha({ length: { min: 10, max: 20 } }),
        },
      }
    : {}),
  sends: faker.helpers.arrayElement(["ok", "failing"] as const),
  state: {
    level: faker.helpers.arrayElement(["ok", "warn", "fail"] as const),
    words: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...(faker.datatype.boolean()
    ? {
        unhealthy: {
          reason: faker.helpers.arrayElement([
            "not_responding",
            "sends_failing",
            "sign_in_refused",
            "other_server",
          ] as const),
          since: faker.date.past().toISOString().slice(0, 19) + "Z",
        },
      }
    : {}),
  version: faker.string.alpha({ length: { min: 10, max: 20 } }),
  ...overrideResponse,
});

export const getListMediaServerCredentialHoldersResponseMock = (
  overrideResponse: Partial<Extract<HoldersOutputBody, object>> = {},
): HoldersOutputBody => ({
  holders: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      current: faker.datatype.boolean(),
      fetchedAt: faker.date.past().toISOString().slice(0, 19) + "Z",
      node: { id: faker.string.uuid(), name: faker.string.alpha({ length: { min: 10, max: 20 } }) },
    }),
  ),
  ...overrideResponse,
});

export const getListMediaServerLibrariesResponseMock = (
  overrideResponse: Partial<Extract<MediaserversLibraries, object>> = {},
): MediaserversLibraries => ({
  libraries: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      folders: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => faker.string.alpha({ length: { min: 10, max: 20 } }),
      ),
      key: faker.string.alpha({ length: { min: 10, max: 20 } }),
      name: faker.string.alpha({ length: { min: 10, max: 20 } }),
    }),
  ),
  mappings: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      confirmed: faker.datatype.boolean(),
      guess: faker.datatype.boolean(),
      ...(faker.datatype.boolean()
        ? {
            library: {
              folder: faker.string.alpha({ length: { min: 10, max: 20 } }),
              key: faker.string.alpha({ length: { min: 10, max: 20 } }),
              name: faker.string.alpha({ length: { min: 10, max: 20 } }),
            },
          }
        : {}),
      rootId: faker.string.uuid(),
      rootName: faker.string.alpha({ length: { min: 10, max: 20 } }),
      rootNode: {
        id: faker.string.uuid(),
        name: faker.string.alpha({ length: { min: 10, max: 20 } }),
      },
      scanned: faker.datatype.boolean(),
      ...(faker.datatype.boolean()
        ? { serverFolder: faker.string.alpha({ length: { min: 10, max: 20 } }) }
        : {}),
      shown: faker.datatype.boolean(),
      ...(faker.datatype.boolean()
        ? { words: faker.string.alpha({ length: { min: 10, max: 20 } }) }
        : {}),
    }),
  ),
  ...overrideResponse,
});

export const getSaveMediaServerMappingsResponseMock = (
  overrideResponse: Partial<Extract<MappingsOutputBody, object>> = {},
): MappingsOutputBody => ({
  mappings: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      confirmed: faker.datatype.boolean(),
      guess: faker.datatype.boolean(),
      ...(faker.datatype.boolean()
        ? {
            library: {
              folder: faker.string.alpha({ length: { min: 10, max: 20 } }),
              key: faker.string.alpha({ length: { min: 10, max: 20 } }),
              name: faker.string.alpha({ length: { min: 10, max: 20 } }),
            },
          }
        : {}),
      rootId: faker.string.uuid(),
      rootName: faker.string.alpha({ length: { min: 10, max: 20 } }),
      rootNode: {
        id: faker.string.uuid(),
        name: faker.string.alpha({ length: { min: 10, max: 20 } }),
      },
      scanned: faker.datatype.boolean(),
      ...(faker.datatype.boolean()
        ? { serverFolder: faker.string.alpha({ length: { min: 10, max: 20 } }) }
        : {}),
      shown: faker.datatype.boolean(),
      ...(faker.datatype.boolean()
        ? { words: faker.string.alpha({ length: { min: 10, max: 20 } }) }
        : {}),
    }),
  ),
  ...overrideResponse,
});

export const getGetMediaServerPlaybackResponseMock = (
  overrideResponse: Partial<Extract<PlaybackReport, object>> = {},
): PlaybackReport => ({
  players: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      directPlays: faker.number.int({ min: 0 }),
      directStreams: faker.number.int({ min: 0 }),
      groups: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          cause: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
            () => ({
              choosable: faker.datatype.boolean(),
              dimension: faker.helpers.arrayElement([
                "resolution",
                "video_codec",
                "hdr",
                "audio_codec",
                "channels",
                "container",
                "subtitles",
                "audio_track",
                "stream_count",
                "video_profile",
                "bit_depth",
                "frame_rate",
                "video_shape",
                "audio_format",
                "bitrate",
                "unreadable",
                "player_error",
                "unknown",
              ] as const),
              value: faker.string.alpha({ length: { min: 10, max: 20 } }),
            }),
          ),
          dimensions: Array.from(
            { length: faker.number.int({ min: 1, max: 10 }) },
            (_, i) => i + 1,
          ).map(() => ({
            choosable: faker.datatype.boolean(),
            dimension: faker.helpers.arrayElement([
              "resolution",
              "video_codec",
              "hdr",
              "audio_codec",
              "channels",
              "container",
              "subtitles",
              "audio_track",
              "stream_count",
              "video_profile",
              "bit_depth",
              "frame_rate",
              "video_shape",
              "audio_format",
              "bitrate",
              "unreadable",
              "player_error",
              "unknown",
            ] as const),
            value: faker.string.alpha({ length: { min: 10, max: 20 } }),
          })),
          outcomes: Array.from(
            { length: faker.number.int({ min: 1, max: 10 }) },
            (_, i) => i + 1,
          ).map(() => ({
            ...(faker.datatype.boolean()
              ? {
                  evidence: Array.from(
                    { length: faker.number.int({ min: 1, max: 10 }) },
                    (_, i) => i + 1,
                  ).map(() => ({
                    contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
                    fact: faker.helpers.arrayElement([
                      "container",
                      "bitrate",
                      "resolution",
                      "video_codec",
                      "video_profile",
                      "bit_depth",
                      "hdr",
                      "dolby_vision",
                      "audio_codec",
                      "channels",
                      "subtitle_codec",
                      "subtitle_image",
                    ] as const),
                    playId: faker.string.uuid(),
                    startedAt: faker.date.past().toISOString().slice(0, 19) + "Z",
                    title: faker.string.alpha({ length: { min: 10, max: 20 } }),
                    value: faker.string.alpha({ length: { min: 10, max: 20 } }),
                    workId: faker.string.uuid(),
                  })),
                }
              : {}),
            kind: faker.helpers.arrayElement([
              "version",
              "suggest",
              "existing",
              "no_target",
              "unproven",
              "steps",
            ] as const),
            ...(faker.datatype.boolean()
              ? {
                  missing: {
                    choosable: faker.datatype.boolean(),
                    dimension: faker.helpers.arrayElement([
                      "resolution",
                      "video_codec",
                      "hdr",
                      "audio_codec",
                      "channels",
                      "container",
                      "subtitles",
                      "audio_track",
                      "stream_count",
                      "video_profile",
                      "bit_depth",
                      "frame_rate",
                      "video_shape",
                      "audio_format",
                      "bitrate",
                      "unreadable",
                      "player_error",
                      "unknown",
                    ] as const),
                    value: faker.string.alpha({ length: { min: 10, max: 20 } }),
                  },
                }
              : {}),
            plays: faker.number.int({ min: 1 }),
            ...(faker.datatype.boolean()
              ? {
                  suggestion: {
                    blocked: Array.from(
                      { length: faker.number.int({ min: 1, max: 10 }) },
                      (_, i) => i + 1,
                    ).map(() => ({
                      choosable: faker.datatype.boolean(),
                      dimension: faker.helpers.arrayElement([
                        "resolution",
                        "video_codec",
                        "hdr",
                        "audio_codec",
                        "channels",
                        "container",
                        "subtitles",
                        "audio_track",
                        "stream_count",
                        "video_profile",
                        "bit_depth",
                        "frame_rate",
                        "video_shape",
                        "audio_format",
                        "bitrate",
                        "unreadable",
                        "player_error",
                        "unknown",
                      ] as const),
                      value: faker.string.alpha({ length: { min: 10, max: 20 } }),
                    })),
                    highest: faker.helpers.arrayElement([
                      "2160p",
                      "1080p",
                      "720p",
                      "480p",
                    ] as const),
                    name: faker.string.alpha({ length: { min: 10, max: 20 } }),
                    notAudioCodecs: faker.helpers.arrayElements([
                      "TrueHD",
                      "DTS-HD MA",
                      "DTS",
                      "DD+",
                      "DD",
                      "AAC",
                      "FLAC",
                      "PCM",
                      "Opus",
                      "MP3",
                    ] as const),
                    notChannels: faker.helpers.arrayElements(["7.1", "5.1", "2.0", "1.0"] as const),
                    notHdr: faker.helpers.arrayElements([
                      "DV",
                      "HDR10+",
                      "HDR10",
                      "HLG",
                      "SDR",
                    ] as const),
                    unproven: Array.from(
                      { length: faker.number.int({ min: 1, max: 10 }) },
                      (_, i) => i + 1,
                    ).map(() => ({
                      choosable: faker.datatype.boolean(),
                      dimension: faker.helpers.arrayElement([
                        "resolution",
                        "video_codec",
                        "hdr",
                        "audio_codec",
                        "channels",
                        "container",
                        "subtitles",
                        "audio_track",
                        "stream_count",
                        "video_profile",
                        "bit_depth",
                        "frame_rate",
                        "video_shape",
                        "audio_format",
                        "bitrate",
                        "unreadable",
                        "player_error",
                        "unknown",
                      ] as const),
                      value: faker.string.alpha({ length: { min: 10, max: 20 } }),
                    })),
                    videoCodecs: faker.helpers.arrayElements([
                      "x264",
                      "x265",
                      "AV1",
                      "VP9",
                      "XviD",
                      "MPEG2",
                    ] as const),
                  },
                }
              : {}),
            ...(faker.datatype.boolean()
              ? {
                  target: {
                    id: faker.string.uuid(),
                    name: faker.string.alpha({ length: { min: 10, max: 20 } }),
                  },
                }
              : {}),
            ...(faker.datatype.boolean()
              ? {
                  version: {
                    fileId: faker.string.uuid(),
                    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
                    separateItem: faker.datatype.boolean(),
                  },
                }
              : {}),
            ...(faker.datatype.boolean()
              ? {
                  works: Array.from(
                    { length: faker.number.int({ min: 1, max: 10 }) },
                    (_, i) => i + 1,
                  ).map(() => ({
                    contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
                    ...(faker.datatype.boolean()
                      ? {
                          fact: {
                            fact: faker.helpers.arrayElement([
                              "container",
                              "bitrate",
                              "resolution",
                              "video_codec",
                              "video_profile",
                              "bit_depth",
                              "hdr",
                              "dolby_vision",
                              "audio_codec",
                              "channels",
                              "subtitle_codec",
                              "subtitle_image",
                            ] as const),
                            value: faker.string.alpha({ length: { min: 10, max: 20 } }),
                          },
                        }
                      : {}),
                    itemId: faker.string.uuid(),
                    ...(faker.datatype.boolean()
                      ? {
                          profile: {
                            id: faker.string.uuid(),
                            name: faker.string.alpha({ length: { min: 10, max: 20 } }),
                          },
                        }
                      : {}),
                    state: faker.helpers.arrayElement([
                      "no_file",
                      "not_in_profile",
                      "not_listed",
                      "not_proven",
                    ] as const),
                    title: faker.string.alpha({ length: { min: 10, max: 20 } }),
                    workId: faker.string.uuid(),
                  })),
                }
              : {}),
          })),
          plays: faker.number.int({ min: 1 }),
          reasons: Array.from(
            { length: faker.number.int({ min: 1, max: 10 }) },
            (_, i) => i + 1,
          ).map(() => faker.string.alpha({ length: { min: 10, max: 20 } })),
          targets: Array.from(
            { length: faker.number.int({ min: 1, max: 10 }) },
            (_, i) => i + 1,
          ).map(() => ({
            id: faker.string.uuid(),
            name: faker.string.alpha({ length: { min: 10, max: 20 } }),
          })),
        }),
      ),
      key: faker.string.alpha({ length: { min: 10, max: 20 } }),
      lastPlayedAt: faker.date.past().toISOString().slice(0, 19) + "Z",
      name: faker.string.alpha({ length: { min: 10, max: 20 } }),
      platform: faker.string.alpha({ length: { min: 10, max: 20 } }),
      plays: faker.number.int({ min: 0 }),
      product: faker.string.alpha({ length: { min: 10, max: 20 } }),
      transcoded: faker.number.int({ min: 0 }),
      unmatched: faker.number.int({ min: 0 }),
    }),
  ),
  plays: faker.number.int({ min: 0 }),
  plex: faker.datatype.boolean(),
  reachable: faker.datatype.boolean(),
  since: faker.date.past().toISOString().slice(0, 19) + "Z",
  transcoded: faker.number.int({ min: 0 }),
  unmatched: faker.number.int({ min: 0 }),
  window: faker.number.int({ min: 1 }),
  ...overrideResponse,
});

export const getListMediaServerPlaysResponseMock = (
  overrideResponse: Partial<Extract<MediaserversPlays, object>> = {},
): MediaserversPlays => ({
  ...(faker.datatype.boolean()
    ? { next: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  plays: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    audio: faker.helpers.arrayElement(["direct", "transcode", "none"] as const),
    decision: faker.helpers.arrayElement(["direct_play", "direct_stream", "transcode"] as const),
    endedAt: faker.helpers.arrayElement([faker.date.past().toISOString().slice(0, 19) + "Z", null]),
    hardware: faker.datatype.boolean(),
    id: faker.string.uuid(),
    lastSeenAt: faker.date.past().toISOString().slice(0, 19) + "Z",
    path: faker.string.alpha({ length: { min: 10, max: 20 } }),
    platform: faker.string.alpha({ length: { min: 10, max: 20 } }),
    player: faker.string.alpha({ length: { min: 10, max: 20 } }),
    playerKey: faker.string.alpha({ length: { min: 10, max: 20 } }),
    product: faker.string.alpha({ length: { min: 10, max: 20 } }),
    reasons: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
      () => faker.string.alpha({ length: { min: 10, max: 20 } }),
    ),
    received: {
      audioCodec: faker.helpers.arrayElement([
        faker.string.alpha({ length: { min: 10, max: 20 } }),
        null,
      ]),
      bitrate: faker.helpers.arrayElement([faker.number.int(), null]),
      channels: faker.helpers.arrayElement([faker.number.int(), null]),
      container: faker.helpers.arrayElement([
        faker.string.alpha({ length: { min: 10, max: 20 } }),
        null,
      ]),
      height: faker.helpers.arrayElement([faker.number.int(), null]),
      videoCodec: faker.helpers.arrayElement([
        faker.string.alpha({ length: { min: 10, max: 20 } }),
        null,
      ]),
    },
    startedAt: faker.date.past().toISOString().slice(0, 19) + "Z",
    subtitles: faker.helpers.arrayElement(["none", "direct", "burned"] as const),
    user: faker.string.alpha({ length: { min: 10, max: 20 } }),
    video: faker.helpers.arrayElement(["direct", "transcode", "none"] as const),
    ...(faker.datatype.boolean()
      ? {
          work: {
            label: faker.string.alpha({ length: { min: 10, max: 20 } }),
            title: faker.string.alpha({ length: { min: 10, max: 20 } }),
            workId: faker.string.uuid(),
          },
        }
      : {}),
  })),
  ...overrideResponse,
});

export const getListMediaServerSessionsResponseMock = (
  overrideResponse: Partial<Extract<MediaserversSessions, object>> = {},
): MediaserversSessions => ({
  reachable: faker.datatype.boolean(),
  sessions: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      audio: faker.helpers.arrayElement(["direct", "transcode", "none"] as const),
      decision: faker.helpers.arrayElement(["direct_play", "direct_stream", "transcode"] as const),
      hardware: faker.datatype.boolean(),
      path: faker.string.alpha({ length: { min: 10, max: 20 } }),
      playId: faker.string.uuid(),
      player: faker.string.alpha({ length: { min: 10, max: 20 } }),
      product: faker.string.alpha({ length: { min: 10, max: 20 } }),
      reasons: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => faker.string.alpha({ length: { min: 10, max: 20 } }),
      ),
      startedAt: faker.date.past().toISOString().slice(0, 19) + "Z",
      subtitles: faker.helpers.arrayElement(["none", "direct", "burned"] as const),
      user: faker.string.alpha({ length: { min: 10, max: 20 } }),
      video: faker.helpers.arrayElement(["direct", "transcode", "none"] as const),
      ...(faker.datatype.boolean()
        ? {
            work: {
              label: faker.string.alpha({ length: { min: 10, max: 20 } }),
              title: faker.string.alpha({ length: { min: 10, max: 20 } }),
              workId: faker.string.uuid(),
            },
          }
        : {}),
    }),
  ),
  ...overrideResponse,
});

export const getTestMediaServerResponseMock = (
  overrideResponse: Partial<Extract<MediaserversTested, object>> = {},
): MediaserversTested => ({
  controller: {
    ok: faker.datatype.boolean(),
    words: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  fallback: faker.helpers.arrayElement(["available", "none", "untested"] as const),
  reaching: {
    ok: faker.datatype.boolean(),
    words: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getListMediaServerUsersResponseMock = (
  overrideResponse: Partial<Extract<ServerUsersOutputBody, object>> = {},
): ServerUsersOutputBody => ({
  users: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    id: faker.string.alpha({ length: { min: 10, max: 20 } }),
    name: faker.string.alpha({ length: { min: 10, max: 20 } }),
  })),
  ...overrideResponse,
});

export const getListMyMediaServerAccessMockHandler = (
  overrideResponse?:
    | MediaserversMyAccess
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<MediaserversMyAccess> | MediaserversMyAccess),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/account/media-servers",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getListMyMediaServerAccessResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getUseAnotherPlexAccountMockHandler = (
  overrideResponse?:
    | void
    | ((info: Parameters<Parameters<typeof http.delete>[1]>[0]) => Promise<void> | void),
  options?: RequestHandlerOptions,
) => {
  return http.delete(
    "*/api/v1/account/media-servers/plex",
    async (info: Parameters<Parameters<typeof http.delete>[1]>[0]) => {
      if (typeof overrideResponse === "function") {
        await overrideResponse(info);
      }

      return new HttpResponse(null, { status: 204 });
    },
    options,
  );
};

export const getStartMemberPlexSignInMockHandler = (
  overrideResponse?:
    | MediaserversMemberPin
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<MediaserversMemberPin> | MediaserversMemberPin),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/account/media-servers/plex/pin",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getStartMemberPlexSignInResponseMock(),
        { status: 201 },
      );
    },
    options,
  );
};

export const getGetMemberPlexSignInMockHandler = (
  overrideResponse?:
    | MediaserversMemberPinState
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<MediaserversMemberPinState> | MediaserversMemberPinState),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/account/media-servers/plex/pin/:id",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getGetMemberPlexSignInResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getMakeMediaServerAccountMockHandler = (
  overrideResponse?:
    | MediaserversMyAccessRow
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<MediaserversMyAccessRow> | MediaserversMyAccessRow),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/account/media-servers/:accessId/account",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getMakeMediaServerAccountResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getCheckMyMediaServerAccessMockHandler = (
  overrideResponse?:
    | MediaserversMyAccessRow
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<MediaserversMyAccessRow> | MediaserversMyAccessRow),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/account/media-servers/:accessId/check",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getCheckMyMediaServerAccessResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getOfferMediaServerMockHandler = (
  overrideResponse?:
    | MediaserversActed
    | ((
        info: Parameters<Parameters<typeof http.put>[1]>[0],
      ) => Promise<MediaserversActed> | MediaserversActed),
  options?: RequestHandlerOptions,
) => {
  return http.put(
    "*/api/v1/accounts/:id/media-servers/:serverId",
    async (info: Parameters<Parameters<typeof http.put>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getOfferMediaServerResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getListMediaServersMockHandler = (
  overrideResponse?:
    | ServersOutputBody
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<ServersOutputBody> | ServersOutputBody),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/media-servers",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getListMediaServersResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getAddMediaServerMockHandler = (
  overrideResponse?:
    | MediaserversServerView
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<MediaserversServerView> | MediaserversServerView),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/media-servers",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getAddMediaServerResponseMock(),
        { status: 201 },
      );
    },
    options,
  );
};

export const getListMediaServerAccessMockHandler = (
  overrideResponse?:
    | MediaserversAccessList
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<MediaserversAccessList> | MediaserversAccessList),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/media-servers/access",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getListMediaServerAccessResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getRemoveMediaServerAccessMockHandler = (
  overrideResponse?:
    | MediaserversActed
    | ((
        info: Parameters<Parameters<typeof http.delete>[1]>[0],
      ) => Promise<MediaserversActed> | MediaserversActed),
  options?: RequestHandlerOptions,
) => {
  return http.delete(
    "*/api/v1/media-servers/access/:id",
    async (info: Parameters<Parameters<typeof http.delete>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getRemoveMediaServerAccessResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getCheckMediaServerAccessMockHandler = (
  overrideResponse?:
    | MediaserversActed
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<MediaserversActed> | MediaserversActed),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/media-servers/access/:id/check",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getCheckMediaServerAccessResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getLinkMediaServerUserMockHandler = (
  overrideResponse?:
    | MediaserversActed
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<MediaserversActed> | MediaserversActed),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/media-servers/access/:id/link",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getLinkMediaServerUserResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getMarkMediaServerAccessAddedMockHandler = (
  overrideResponse?:
    | MediaserversActed
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<MediaserversActed> | MediaserversActed),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/media-servers/access/:id/mark-added",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getMarkMediaServerAccessAddedResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getShareMediaServerAccessMockHandler = (
  overrideResponse?:
    | MediaserversActed
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<MediaserversActed> | MediaserversActed),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/media-servers/access/:id/share",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getShareMediaServerAccessResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getListMediaServerKindsMockHandler = (
  overrideResponse?:
    | KindsOutputBody
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<KindsOutputBody> | KindsOutputBody),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/media-servers/kinds",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getListMediaServerKindsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getSignOutOfPlexMockHandler = (
  overrideResponse?:
    | void
    | ((info: Parameters<Parameters<typeof http.delete>[1]>[0]) => Promise<void> | void),
  options?: RequestHandlerOptions,
) => {
  return http.delete(
    "*/api/v1/media-servers/plex/account",
    async (info: Parameters<Parameters<typeof http.delete>[1]>[0]) => {
      if (typeof overrideResponse === "function") {
        await overrideResponse(info);
      }

      return new HttpResponse(null, { status: 204 });
    },
    options,
  );
};

export const getGetPlexAccountMockHandler = (
  overrideResponse?:
    | MediaserversAccountView
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<MediaserversAccountView> | MediaserversAccountView),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/media-servers/plex/account",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getGetPlexAccountResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getStartPlexSignInMockHandler = (
  overrideResponse?:
    | MediaserversPlexPin
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<MediaserversPlexPin> | MediaserversPlexPin),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/media-servers/plex/pin",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getStartPlexSignInResponseMock(),
        { status: 201 },
      );
    },
    options,
  );
};

export const getGetPlexSignInMockHandler = (
  overrideResponse?:
    | MediaserversPlexPinState
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<MediaserversPlexPinState> | MediaserversPlexPinState),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/media-servers/plex/pin/:id",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getGetPlexSignInResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getReplacePlexAccountMockHandler = (
  overrideResponse?:
    | MediaserversAccountView
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<MediaserversAccountView> | MediaserversAccountView),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/media-servers/plex/pin/:id/replace",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getReplacePlexAccountResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getListPlexServersMockHandler = (
  overrideResponse?:
    | PlexServersOutputBody
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<PlexServersOutputBody> | PlexServersOutputBody),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/media-servers/plex/servers",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getListPlexServersResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getGetMediaServerSettingsMockHandler = (
  overrideResponse?:
    | MediaserversSettings
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<MediaserversSettings> | MediaserversSettings),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/media-servers/settings",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getGetMediaServerSettingsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getUpdateMediaServerSettingsMockHandler = (
  overrideResponse?:
    | MediaserversSettings
    | ((
        info: Parameters<Parameters<typeof http.patch>[1]>[0],
      ) => Promise<MediaserversSettings> | MediaserversSettings),
  options?: RequestHandlerOptions,
) => {
  return http.patch(
    "*/api/v1/media-servers/settings",
    async (info: Parameters<Parameters<typeof http.patch>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getUpdateMediaServerSettingsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getSignInToMediaServerMockHandler = (
  overrideResponse?:
    | MediaserversSignedIn
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<MediaserversSignedIn> | MediaserversSignedIn),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/media-servers/sign-in",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getSignInToMediaServerResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getRemoveMediaServerMockHandler = (
  overrideResponse?:
    | void
    | ((info: Parameters<Parameters<typeof http.delete>[1]>[0]) => Promise<void> | void),
  options?: RequestHandlerOptions,
) => {
  return http.delete(
    "*/api/v1/media-servers/:id",
    async (info: Parameters<Parameters<typeof http.delete>[1]>[0]) => {
      if (typeof overrideResponse === "function") {
        await overrideResponse(info);
      }

      return new HttpResponse(null, { status: 204 });
    },
    options,
  );
};

export const getGetMediaServerMockHandler = (
  overrideResponse?:
    | MediaserversServerView
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<MediaserversServerView> | MediaserversServerView),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/media-servers/:id",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getGetMediaServerResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getUpdateMediaServerMockHandler = (
  overrideResponse?:
    | MediaserversServerView
    | ((
        info: Parameters<Parameters<typeof http.patch>[1]>[0],
      ) => Promise<MediaserversServerView> | MediaserversServerView),
  options?: RequestHandlerOptions,
) => {
  return http.patch(
    "*/api/v1/media-servers/:id",
    async (info: Parameters<Parameters<typeof http.patch>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getUpdateMediaServerResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getListMediaServerChangesMockHandler = (
  overrideResponse?:
    | MediaserversChanges
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<MediaserversChanges> | MediaserversChanges),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/media-servers/:id/changes",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getListMediaServerChangesResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getConfirmMediaServerIdentityMockHandler = (
  overrideResponse?:
    | MediaserversServerView
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<MediaserversServerView> | MediaserversServerView),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/media-servers/:id/confirm-identity",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getConfirmMediaServerIdentityResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getListMediaServerCredentialHoldersMockHandler = (
  overrideResponse?:
    | HoldersOutputBody
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<HoldersOutputBody> | HoldersOutputBody),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/media-servers/:id/credential-holders",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getListMediaServerCredentialHoldersResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getListMediaServerLibrariesMockHandler = (
  overrideResponse?:
    | MediaserversLibraries
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<MediaserversLibraries> | MediaserversLibraries),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/media-servers/:id/libraries",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getListMediaServerLibrariesResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getSaveMediaServerMappingsMockHandler = (
  overrideResponse?:
    | MappingsOutputBody
    | ((
        info: Parameters<Parameters<typeof http.put>[1]>[0],
      ) => Promise<MappingsOutputBody> | MappingsOutputBody),
  options?: RequestHandlerOptions,
) => {
  return http.put(
    "*/api/v1/media-servers/:id/mappings",
    async (info: Parameters<Parameters<typeof http.put>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getSaveMediaServerMappingsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getGetMediaServerPlaybackMockHandler = (
  overrideResponse?:
    | PlaybackReport
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<PlaybackReport> | PlaybackReport),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/media-servers/:id/playback",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getGetMediaServerPlaybackResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getListMediaServerPlaysMockHandler = (
  overrideResponse?:
    | MediaserversPlays
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<MediaserversPlays> | MediaserversPlays),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/media-servers/:id/plays",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getListMediaServerPlaysResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getRefreshMediaServerMockHandler = (
  overrideResponse?:
    | void
    | ((info: Parameters<Parameters<typeof http.post>[1]>[0]) => Promise<void> | void),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/media-servers/:id/refresh",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      if (typeof overrideResponse === "function") {
        await overrideResponse(info);
      }

      return new HttpResponse(null, { status: 202 });
    },
    options,
  );
};

export const getListMediaServerSessionsMockHandler = (
  overrideResponse?:
    | MediaserversSessions
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<MediaserversSessions> | MediaserversSessions),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/media-servers/:id/sessions",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getListMediaServerSessionsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getTestMediaServerMockHandler = (
  overrideResponse?:
    | MediaserversTested
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<MediaserversTested> | MediaserversTested),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/media-servers/:id/test",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getTestMediaServerResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getListMediaServerUsersMockHandler = (
  overrideResponse?:
    | ServerUsersOutputBody
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<ServerUsersOutputBody> | ServerUsersOutputBody),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/media-servers/:id/users",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getListMediaServerUsersResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};
export const getMediaserversMock = () => [
  getListMyMediaServerAccessMockHandler(),
  getUseAnotherPlexAccountMockHandler(),
  getStartMemberPlexSignInMockHandler(),
  getGetMemberPlexSignInMockHandler(),
  getMakeMediaServerAccountMockHandler(),
  getCheckMyMediaServerAccessMockHandler(),
  getOfferMediaServerMockHandler(),
  getListMediaServersMockHandler(),
  getAddMediaServerMockHandler(),
  getListMediaServerAccessMockHandler(),
  getRemoveMediaServerAccessMockHandler(),
  getCheckMediaServerAccessMockHandler(),
  getLinkMediaServerUserMockHandler(),
  getMarkMediaServerAccessAddedMockHandler(),
  getShareMediaServerAccessMockHandler(),
  getListMediaServerKindsMockHandler(),
  getSignOutOfPlexMockHandler(),
  getGetPlexAccountMockHandler(),
  getStartPlexSignInMockHandler(),
  getGetPlexSignInMockHandler(),
  getReplacePlexAccountMockHandler(),
  getListPlexServersMockHandler(),
  getGetMediaServerSettingsMockHandler(),
  getUpdateMediaServerSettingsMockHandler(),
  getSignInToMediaServerMockHandler(),
  getRemoveMediaServerMockHandler(),
  getGetMediaServerMockHandler(),
  getUpdateMediaServerMockHandler(),
  getListMediaServerChangesMockHandler(),
  getConfirmMediaServerIdentityMockHandler(),
  getListMediaServerCredentialHoldersMockHandler(),
  getListMediaServerLibrariesMockHandler(),
  getSaveMediaServerMappingsMockHandler(),
  getGetMediaServerPlaybackMockHandler(),
  getListMediaServerPlaysMockHandler(),
  getRefreshMediaServerMockHandler(),
  getListMediaServerSessionsMockHandler(),
  getTestMediaServerMockHandler(),
  getListMediaServerUsersMockHandler(),
];
