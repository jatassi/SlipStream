import { faker } from "@faker-js/faker";

import { HttpResponse, http } from "msw";
import type { RequestHandlerOptions } from "msw";

import type {
  RequestsAdminPage,
  RequestsApproved,
  RequestsDetail,
  RequestsLibraryPage,
  RequestsMade,
  RequestsMemberPage,
  RequestsMemberRequest,
  RequestsMemberRequests,
  RequestsMemberStatus,
  RequestsMemberWork,
  RequestsOutcomes,
  RequestsRequestSettings,
  RequestsSearchResults,
  RequestsUsage,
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
  WorksDateValue,
  WorksDurationValue,
  WorksLinkValue,
  WorksNumberValue,
  WorksPeopleValue,
  WorksTextValue,
  WorksTextsValue,
} from "../../model";

export const getListMemberLibraryResponseMock = (
  overrideResponse: Partial<Extract<RequestsLibraryPage, object>> = {},
): RequestsLibraryPage => ({
  ...(faker.datatype.boolean()
    ? { next: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  rows: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    addedAt: faker.date.past().toISOString().slice(0, 19) + "Z",
    contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
    cuts: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
      faker.string.alpha({ length: { min: 10, max: 20 } }),
    ),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    poster: faker.helpers.arrayElement([
      faker.string.alpha({ length: { min: 10, max: 20 } }),
      null,
    ]),
    standing: {
      availability: faker.helpers.arrayElement([
        "none",
        "partly",
        "requested",
        "playable",
      ] as const),
      ready: {
        items: faker.number.int({ min: 0 }),
        levels: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
          () => ({
            key: faker.string.alpha({ length: { min: 10, max: 20 } }),
            label: faker.string.alpha({ length: { min: 10, max: 20 } }),
            number: faker.number.int(),
          }),
        ),
        playable: faker.number.int({ min: 0 }),
        released: faker.number.int({ min: 0 }),
      },
      releaseDay: faker.helpers.arrayElement([faker.date.past().toISOString().slice(0, 10), null]),
      request: faker.helpers.arrayElement([
        {
          delayed: faker.datatype.boolean(),
          following: faker.datatype.boolean(),
          gone: faker.datatype.boolean(),
          id: faker.string.uuid(),
          mine: faker.datatype.boolean(),
          progress: faker.helpers.arrayElement([
            { done: faker.number.int({ min: 0 }), total: faker.number.int({ min: 0 }) },
            null,
          ]),
          releaseDay: faker.helpers.arrayElement([
            faker.date.past().toISOString().slice(0, 10),
            null,
          ]),
          requester: faker.helpers.arrayElement([
            faker.string.alpha({ length: { min: 10, max: 20 } }),
            null,
          ]),
          stage: faker.helpers.arrayElement([
            "pending",
            "approved",
            "searching",
            "downloading",
            "processing",
            "available",
            "denied",
          ] as const),
          unreleased: faker.datatype.boolean(),
        },
        null,
      ]),
      unreleased: faker.datatype.boolean(),
      workId: faker.helpers.arrayElement([faker.string.uuid(), null]),
    },
    year: faker.helpers.arrayElement([faker.number.int(), null]),
  })),
  ...overrideResponse,
});

export const getListMyRequestsResponseMock = (
  overrideResponse: Partial<Extract<RequestsMemberPage, object>> = {},
): RequestsMemberPage => ({
  counts: faker.helpers.arrayElement([
    {
      available: faker.number.int({ min: 0 }),
      denied: faker.number.int({ min: 0 }),
      inProgress: faker.number.int({ min: 0 }),
      pending: faker.number.int({ min: 0 }),
    },
    null,
  ]),
  ...(faker.datatype.boolean()
    ? { next: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  rows: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    approval: faker.helpers.arrayElement([
      faker.helpers.arrayElement(["admin", "auto", "own", "library"] as const),
      null,
    ]),
    availableAt: faker.helpers.arrayElement([
      faker.date.past().toISOString().slice(0, 19) + "Z",
      null,
    ]),
    contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
    decidedAt: faker.helpers.arrayElement([
      faker.date.past().toISOString().slice(0, 19) + "Z",
      null,
    ]),
    delayed: faker.datatype.boolean(),
    deniedBy: faker.helpers.arrayElement([
      faker.string.alpha({ length: { min: 10, max: 20 } }),
      null,
    ]),
    ...(faker.datatype.boolean()
      ? { followedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    following: faker.datatype.boolean(),
    future: faker.datatype.boolean(),
    gone: faker.datatype.boolean(),
    id: faker.string.uuid(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    levels: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
      () => ({
        key: faker.string.alpha({ length: { min: 10, max: 20 } }),
        label: faker.string.alpha({ length: { min: 10, max: 20 } }),
        progress: faker.helpers.arrayElement([
          { done: faker.number.int({ min: 0 }), total: faker.number.int({ min: 0 }) },
          null,
        ]),
        stage: faker.helpers.arrayElement([
          "pending",
          "approved",
          "searching",
          "downloading",
          "processing",
          "available",
          "denied",
        ] as const),
      }),
    ),
    madeAt: faker.date.past().toISOString().slice(0, 19) + "Z",
    mine: faker.datatype.boolean(),
    ...(faker.datatype.boolean()
      ? { note: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    picks: {
      items: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          in: faker.helpers.arrayElement([
            {
              key: faker.string.alpha({ length: { min: 10, max: 20 } }),
              label: faker.string.alpha({ length: { min: 10, max: 20 } }),
            },
            null,
          ]),
          key: faker.string.alpha({ length: { min: 10, max: 20 } }),
          label: faker.string.alpha({ length: { min: 10, max: 20 } }),
        }),
      ),
      levels: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          key: faker.string.alpha({ length: { min: 10, max: 20 } }),
          label: faker.string.alpha({ length: { min: 10, max: 20 } }),
        }),
      ),
    },
    poster: faker.helpers.arrayElement([
      faker.string.alpha({ length: { min: 10, max: 20 } }),
      null,
    ]),
    progress: faker.helpers.arrayElement([
      { done: faker.number.int({ min: 0 }), total: faker.number.int({ min: 0 }) },
      null,
    ]),
    ...(faker.datatype.boolean()
      ? { reason: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    releaseDay: faker.helpers.arrayElement([faker.date.past().toISOString().slice(0, 10), null]),
    requester: faker.helpers.arrayElement([
      faker.string.alpha({ length: { min: 10, max: 20 } }),
      null,
    ]),
    stage: faker.helpers.arrayElement([
      "pending",
      "approved",
      "searching",
      "downloading",
      "processing",
      "available",
      "denied",
    ] as const),
    unreleased: faker.datatype.boolean(),
    watchers: faker.number.int({ min: 0 }),
    workId: faker.helpers.arrayElement([faker.string.uuid(), null]),
  })),
  ...overrideResponse,
});

export const getMakeRequestResponseMock = (
  overrideResponse: Partial<Extract<RequestsMade, object>> = {},
): RequestsMade => ({
  covered: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      covers: {
        items: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
          () => ({
            in: faker.helpers.arrayElement([
              {
                key: faker.string.alpha({ length: { min: 10, max: 20 } }),
                label: faker.string.alpha({ length: { min: 10, max: 20 } }),
              },
              null,
            ]),
            key: faker.string.alpha({ length: { min: 10, max: 20 } }),
            label: faker.string.alpha({ length: { min: 10, max: 20 } }),
          }),
        ),
        levels: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
          () => ({
            key: faker.string.alpha({ length: { min: 10, max: 20 } }),
            label: faker.string.alpha({ length: { min: 10, max: 20 } }),
          }),
        ),
      },
      following: faker.datatype.boolean(),
      id: faker.string.uuid(),
      requester: faker.helpers.arrayElement([
        faker.string.alpha({ length: { min: 10, max: 20 } }),
        null,
      ]),
      stage: faker.helpers.arrayElement([
        "pending",
        "approved",
        "searching",
        "downloading",
        "processing",
        "available",
        "denied",
      ] as const),
    }),
  ),
  request: {
    approval: faker.helpers.arrayElement([
      faker.helpers.arrayElement(["admin", "auto", "own", "library"] as const),
      null,
    ]),
    availableAt: faker.helpers.arrayElement([
      faker.date.past().toISOString().slice(0, 19) + "Z",
      null,
    ]),
    contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
    decidedAt: faker.helpers.arrayElement([
      faker.date.past().toISOString().slice(0, 19) + "Z",
      null,
    ]),
    delayed: faker.datatype.boolean(),
    deniedBy: faker.helpers.arrayElement([
      faker.string.alpha({ length: { min: 10, max: 20 } }),
      null,
    ]),
    ...(faker.datatype.boolean()
      ? { followedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    following: faker.datatype.boolean(),
    future: faker.datatype.boolean(),
    gone: faker.datatype.boolean(),
    id: faker.string.uuid(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    levels: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
      () => ({
        key: faker.string.alpha({ length: { min: 10, max: 20 } }),
        label: faker.string.alpha({ length: { min: 10, max: 20 } }),
        progress: faker.helpers.arrayElement([
          { done: faker.number.int({ min: 0 }), total: faker.number.int({ min: 0 }) },
          null,
        ]),
        stage: faker.helpers.arrayElement([
          "pending",
          "approved",
          "searching",
          "downloading",
          "processing",
          "available",
          "denied",
        ] as const),
      }),
    ),
    madeAt: faker.date.past().toISOString().slice(0, 19) + "Z",
    mine: faker.datatype.boolean(),
    ...(faker.datatype.boolean()
      ? { note: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    picks: {
      items: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          in: faker.helpers.arrayElement([
            {
              key: faker.string.alpha({ length: { min: 10, max: 20 } }),
              label: faker.string.alpha({ length: { min: 10, max: 20 } }),
            },
            null,
          ]),
          key: faker.string.alpha({ length: { min: 10, max: 20 } }),
          label: faker.string.alpha({ length: { min: 10, max: 20 } }),
        }),
      ),
      levels: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          key: faker.string.alpha({ length: { min: 10, max: 20 } }),
          label: faker.string.alpha({ length: { min: 10, max: 20 } }),
        }),
      ),
    },
    poster: faker.helpers.arrayElement([
      faker.string.alpha({ length: { min: 10, max: 20 } }),
      null,
    ]),
    progress: faker.helpers.arrayElement([
      { done: faker.number.int({ min: 0 }), total: faker.number.int({ min: 0 }) },
      null,
    ]),
    ...(faker.datatype.boolean()
      ? { reason: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    releaseDay: faker.helpers.arrayElement([faker.date.past().toISOString().slice(0, 10), null]),
    requester: faker.helpers.arrayElement([
      faker.string.alpha({ length: { min: 10, max: 20 } }),
      null,
    ]),
    stage: faker.helpers.arrayElement([
      "pending",
      "approved",
      "searching",
      "downloading",
      "processing",
      "available",
      "denied",
    ] as const),
    unreleased: faker.datatype.boolean(),
    watchers: faker.number.int({ min: 0 }),
    workId: faker.helpers.arrayElement([faker.string.uuid(), null]),
  },
  ...overrideResponse,
});

export const getSearchRequestableResponseMock = (
  overrideResponse: Partial<Extract<RequestsSearchResults, object>> = {},
): RequestsSearchResults => ({
  missing: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  results: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
      key: faker.string.alpha({ length: { min: 10, max: 20 } }),
      label: faker.string.alpha({ length: { min: 10, max: 20 } }),
      overview: faker.string.alpha({ length: { min: 10, max: 20 } }),
      poster: faker.helpers.arrayElement([
        faker.string.alpha({ length: { min: 10, max: 20 } }),
        null,
      ]),
      standing: {
        availability: faker.helpers.arrayElement([
          "none",
          "partly",
          "requested",
          "playable",
        ] as const),
        ready: {
          items: faker.number.int({ min: 0 }),
          levels: Array.from(
            { length: faker.number.int({ min: 1, max: 10 }) },
            (_, i) => i + 1,
          ).map(() => ({
            key: faker.string.alpha({ length: { min: 10, max: 20 } }),
            label: faker.string.alpha({ length: { min: 10, max: 20 } }),
            number: faker.number.int(),
          })),
          playable: faker.number.int({ min: 0 }),
          released: faker.number.int({ min: 0 }),
        },
        releaseDay: faker.helpers.arrayElement([
          faker.date.past().toISOString().slice(0, 10),
          null,
        ]),
        request: faker.helpers.arrayElement([
          {
            delayed: faker.datatype.boolean(),
            following: faker.datatype.boolean(),
            gone: faker.datatype.boolean(),
            id: faker.string.uuid(),
            mine: faker.datatype.boolean(),
            progress: faker.helpers.arrayElement([
              { done: faker.number.int({ min: 0 }), total: faker.number.int({ min: 0 }) },
              null,
            ]),
            releaseDay: faker.helpers.arrayElement([
              faker.date.past().toISOString().slice(0, 10),
              null,
            ]),
            requester: faker.helpers.arrayElement([
              faker.string.alpha({ length: { min: 10, max: 20 } }),
              null,
            ]),
            stage: faker.helpers.arrayElement([
              "pending",
              "approved",
              "searching",
              "downloading",
              "processing",
              "available",
              "denied",
            ] as const),
            unreleased: faker.datatype.boolean(),
          },
          null,
        ]),
        unreleased: faker.datatype.boolean(),
        workId: faker.helpers.arrayElement([faker.string.uuid(), null]),
      },
      year: faker.helpers.arrayElement([faker.number.int(), null]),
    }),
  ),
  ...overrideResponse,
});

export const getGetMyRequestsStatusResponseMock = (
  overrideResponse: Partial<Extract<RequestsMemberStatus, object>> = {},
): RequestsMemberStatus => ({
  autoApprove: faker.datatype.boolean(),
  emailWhenReady: faker.datatype.boolean(),
  mailSetUp: faker.datatype.boolean(),
  open: faker.datatype.boolean(),
  types: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
    limit: faker.helpers.arrayElement([faker.number.int({ min: 0, max: 100 }), null]),
    noun: {
      many: faker.string.alpha({ length: { min: 10, max: 20 } }),
      one: faker.string.alpha({ length: { min: 10, max: 20 } }),
    },
    renewsAt: faker.date.past().toISOString().slice(0, 19) + "Z",
    used: faker.number.int({ min: 0 }),
  })),
  zone: faker.string.alpha({ length: { min: 10, max: 20 } }),
  ...overrideResponse,
});

export const getGetMyRequestResponseMock = (
  overrideResponse: Partial<Extract<RequestsMemberRequest, object>> = {},
): RequestsMemberRequest => ({
  approval: faker.helpers.arrayElement([
    faker.helpers.arrayElement(["admin", "auto", "own", "library"] as const),
    null,
  ]),
  availableAt: faker.helpers.arrayElement([
    faker.date.past().toISOString().slice(0, 19) + "Z",
    null,
  ]),
  contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
  decidedAt: faker.helpers.arrayElement([faker.date.past().toISOString().slice(0, 19) + "Z", null]),
  delayed: faker.datatype.boolean(),
  deniedBy: faker.helpers.arrayElement([
    faker.string.alpha({ length: { min: 10, max: 20 } }),
    null,
  ]),
  ...(faker.datatype.boolean()
    ? { followedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  following: faker.datatype.boolean(),
  future: faker.datatype.boolean(),
  gone: faker.datatype.boolean(),
  id: faker.string.uuid(),
  key: faker.string.alpha({ length: { min: 10, max: 20 } }),
  label: faker.string.alpha({ length: { min: 10, max: 20 } }),
  levels: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      key: faker.string.alpha({ length: { min: 10, max: 20 } }),
      label: faker.string.alpha({ length: { min: 10, max: 20 } }),
      progress: faker.helpers.arrayElement([
        { done: faker.number.int({ min: 0 }), total: faker.number.int({ min: 0 }) },
        null,
      ]),
      stage: faker.helpers.arrayElement([
        "pending",
        "approved",
        "searching",
        "downloading",
        "processing",
        "available",
        "denied",
      ] as const),
    }),
  ),
  madeAt: faker.date.past().toISOString().slice(0, 19) + "Z",
  mine: faker.datatype.boolean(),
  ...(faker.datatype.boolean()
    ? { note: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  picks: {
    items: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
      () => ({
        in: faker.helpers.arrayElement([
          {
            key: faker.string.alpha({ length: { min: 10, max: 20 } }),
            label: faker.string.alpha({ length: { min: 10, max: 20 } }),
          },
          null,
        ]),
        key: faker.string.alpha({ length: { min: 10, max: 20 } }),
        label: faker.string.alpha({ length: { min: 10, max: 20 } }),
      }),
    ),
    levels: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
      () => ({
        key: faker.string.alpha({ length: { min: 10, max: 20 } }),
        label: faker.string.alpha({ length: { min: 10, max: 20 } }),
      }),
    ),
  },
  poster: faker.helpers.arrayElement([faker.string.alpha({ length: { min: 10, max: 20 } }), null]),
  progress: faker.helpers.arrayElement([
    { done: faker.number.int({ min: 0 }), total: faker.number.int({ min: 0 }) },
    null,
  ]),
  ...(faker.datatype.boolean()
    ? { reason: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  releaseDay: faker.helpers.arrayElement([faker.date.past().toISOString().slice(0, 10), null]),
  requester: faker.helpers.arrayElement([
    faker.string.alpha({ length: { min: 10, max: 20 } }),
    null,
  ]),
  stage: faker.helpers.arrayElement([
    "pending",
    "approved",
    "searching",
    "downloading",
    "processing",
    "available",
    "denied",
  ] as const),
  unreleased: faker.datatype.boolean(),
  watchers: faker.number.int({ min: 0 }),
  workId: faker.helpers.arrayElement([faker.string.uuid(), null]),
  ...overrideResponse,
});

export const getGetMemberWorkResponseWorksTextValueMock = (
  overrideResponse: Partial<WorksTextValue> = {},
): WorksTextValue => ({
  ...{
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["text"] as const),
    text: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  ...overrideResponse,
});

export const getGetMemberWorkResponseWorksNumberValueMock = (
  overrideResponse: Partial<WorksNumberValue> = {},
): WorksNumberValue => ({
  ...{
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["number"] as const),
    number: faker.number.float({ fractionDigits: 2 }),
  },
  ...overrideResponse,
});

export const getGetMemberWorkResponseWorksDateValueMock = (
  overrideResponse: Partial<WorksDateValue> = {},
): WorksDateValue => ({
  ...{
    date: faker.helpers.fromRegExp("^[0-9]{4}(-[0-9]{2}(-[0-9]{2})?)?$"),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["date"] as const),
  },
  ...overrideResponse,
});

export const getGetMemberWorkResponseWorksDurationValueMock = (
  overrideResponse: Partial<WorksDurationValue> = {},
): WorksDurationValue => ({
  ...{
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["duration"] as const),
    ms: faker.number.int({ min: 0 }),
  },
  ...overrideResponse,
});

export const getGetMemberWorkResponseWorksTextsValueMock = (
  overrideResponse: Partial<WorksTextsValue> = {},
): WorksTextsValue => ({
  ...{
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["texts"] as const),
    texts: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
      faker.string.alpha({ length: { min: 10, max: 20 } }),
    ),
  },
  ...overrideResponse,
});

export const getGetMemberWorkResponseWorksPeopleValueMock = (
  overrideResponse: Partial<WorksPeopleValue> = {},
): WorksPeopleValue => ({
  ...{
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["people"] as const),
    people: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
      () => ({
        department: faker.string.alpha({ length: { min: 10, max: 20 } }),
        name: faker.string.alpha({ length: { min: 10, max: 20 } }),
        photoUrl: faker.helpers.arrayElement([
          faker.string.alpha({ length: { min: 10, max: 20 } }),
          null,
        ]),
        role: faker.string.alpha({ length: { min: 10, max: 20 } }),
      }),
    ),
  },
  ...overrideResponse,
});

export const getGetMemberWorkResponseWorksLinkValueMock = (
  overrideResponse: Partial<WorksLinkValue> = {},
): WorksLinkValue => ({
  ...{
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    kind: faker.helpers.arrayElement(["link"] as const),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    url: faker.internet.url(),
  },
  ...overrideResponse,
});

export const getGetMemberWorkResponseMock = (
  overrideResponse: Partial<Extract<RequestsMemberWork, object>> = {},
): RequestsMemberWork => ({
  contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
  fields: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.helpers.arrayElement([
      { ...getGetMemberWorkResponseWorksTextValueMock() },
      { ...getGetMemberWorkResponseWorksNumberValueMock() },
      { ...getGetMemberWorkResponseWorksDateValueMock() },
      { ...getGetMemberWorkResponseWorksDurationValueMock() },
      { ...getGetMemberWorkResponseWorksTextsValueMock() },
      { ...getGetMemberWorkResponseWorksPeopleValueMock() },
      { ...getGetMemberWorkResponseWorksLinkValueMock() },
    ]),
  ),
  grows: faker.datatype.boolean(),
  inLibrary: faker.datatype.boolean(),
  items: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    cuts: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
      faker.string.alpha({ length: { min: 10, max: 20 } }),
    ),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    playable: faker.datatype.boolean(),
    releaseDay: faker.helpers.arrayElement([faker.date.past().toISOString().slice(0, 10), null]),
    released: faker.datatype.boolean(),
    request: faker.helpers.arrayElement([
      {
        delayed: faker.datatype.boolean(),
        following: faker.datatype.boolean(),
        gone: faker.datatype.boolean(),
        id: faker.string.uuid(),
        mine: faker.datatype.boolean(),
        progress: faker.helpers.arrayElement([
          { done: faker.number.int({ min: 0 }), total: faker.number.int({ min: 0 }) },
          null,
        ]),
        releaseDay: faker.helpers.arrayElement([
          faker.date.past().toISOString().slice(0, 10),
          null,
        ]),
        requester: faker.helpers.arrayElement([
          faker.string.alpha({ length: { min: 10, max: 20 } }),
          null,
        ]),
        stage: faker.helpers.arrayElement([
          "pending",
          "approved",
          "searching",
          "downloading",
          "processing",
          "available",
          "denied",
        ] as const),
        unreleased: faker.datatype.boolean(),
      },
      null,
    ]),
  })),
  key: faker.string.alpha({ length: { min: 10, max: 20 } }),
  label: faker.string.alpha({ length: { min: 10, max: 20 } }),
  levels: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      aside: faker.datatype.boolean(),
      items: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          cuts: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
            () => faker.string.alpha({ length: { min: 10, max: 20 } }),
          ),
          key: faker.string.alpha({ length: { min: 10, max: 20 } }),
          label: faker.string.alpha({ length: { min: 10, max: 20 } }),
          playable: faker.datatype.boolean(),
          releaseDay: faker.helpers.arrayElement([
            faker.date.past().toISOString().slice(0, 10),
            null,
          ]),
          released: faker.datatype.boolean(),
          request: faker.helpers.arrayElement([
            {
              delayed: faker.datatype.boolean(),
              following: faker.datatype.boolean(),
              gone: faker.datatype.boolean(),
              id: faker.string.uuid(),
              mine: faker.datatype.boolean(),
              progress: faker.helpers.arrayElement([
                { done: faker.number.int({ min: 0 }), total: faker.number.int({ min: 0 }) },
                null,
              ]),
              releaseDay: faker.helpers.arrayElement([
                faker.date.past().toISOString().slice(0, 10),
                null,
              ]),
              requester: faker.helpers.arrayElement([
                faker.string.alpha({ length: { min: 10, max: 20 } }),
                null,
              ]),
              stage: faker.helpers.arrayElement([
                "pending",
                "approved",
                "searching",
                "downloading",
                "processing",
                "available",
                "denied",
              ] as const),
              unreleased: faker.datatype.boolean(),
            },
            null,
          ]),
        }),
      ),
      key: faker.string.alpha({ length: { min: 10, max: 20 } }),
      label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    }),
  ),
  openIn: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      app: faker.string.alpha({ length: { min: 10, max: 20 } }),
      server: faker.string.alpha({ length: { min: 10, max: 20 } }),
      url: faker.internet.url(),
    }),
  ),
  overview: faker.string.alpha({ length: { min: 10, max: 20 } }),
  poster: faker.helpers.arrayElement([faker.string.alpha({ length: { min: 10, max: 20 } }), null]),
  ratings: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      fetchedAt: faker.date.past().toISOString().slice(0, 19) + "Z",
      label: faker.string.alpha({ length: { min: 10, max: 20 } }),
      scale: faker.number.float({ min: 0, fractionDigits: 2 }),
      source: faker.string.alpha({ length: { min: 10, max: 20 } }),
      value: faker.number.float({ min: 0, fractionDigits: 2 }),
      votes: faker.helpers.arrayElement([faker.number.int({ min: 0 }), null]),
    }),
  ),
  requests: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      approval: faker.helpers.arrayElement([
        faker.helpers.arrayElement(["admin", "auto", "own", "library"] as const),
        null,
      ]),
      availableAt: faker.helpers.arrayElement([
        faker.date.past().toISOString().slice(0, 19) + "Z",
        null,
      ]),
      contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
      decidedAt: faker.helpers.arrayElement([
        faker.date.past().toISOString().slice(0, 19) + "Z",
        null,
      ]),
      delayed: faker.datatype.boolean(),
      deniedBy: faker.helpers.arrayElement([
        faker.string.alpha({ length: { min: 10, max: 20 } }),
        null,
      ]),
      ...(faker.datatype.boolean()
        ? { followedBy: faker.string.alpha({ length: { min: 10, max: 20 } }) }
        : {}),
      following: faker.datatype.boolean(),
      future: faker.datatype.boolean(),
      gone: faker.datatype.boolean(),
      id: faker.string.uuid(),
      key: faker.string.alpha({ length: { min: 10, max: 20 } }),
      label: faker.string.alpha({ length: { min: 10, max: 20 } }),
      levels: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          key: faker.string.alpha({ length: { min: 10, max: 20 } }),
          label: faker.string.alpha({ length: { min: 10, max: 20 } }),
          progress: faker.helpers.arrayElement([
            { done: faker.number.int({ min: 0 }), total: faker.number.int({ min: 0 }) },
            null,
          ]),
          stage: faker.helpers.arrayElement([
            "pending",
            "approved",
            "searching",
            "downloading",
            "processing",
            "available",
            "denied",
          ] as const),
        }),
      ),
      madeAt: faker.date.past().toISOString().slice(0, 19) + "Z",
      mine: faker.datatype.boolean(),
      ...(faker.datatype.boolean()
        ? { note: faker.string.alpha({ length: { min: 10, max: 20 } }) }
        : {}),
      picks: {
        items: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
          () => ({
            in: faker.helpers.arrayElement([
              {
                key: faker.string.alpha({ length: { min: 10, max: 20 } }),
                label: faker.string.alpha({ length: { min: 10, max: 20 } }),
              },
              null,
            ]),
            key: faker.string.alpha({ length: { min: 10, max: 20 } }),
            label: faker.string.alpha({ length: { min: 10, max: 20 } }),
          }),
        ),
        levels: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
          () => ({
            key: faker.string.alpha({ length: { min: 10, max: 20 } }),
            label: faker.string.alpha({ length: { min: 10, max: 20 } }),
          }),
        ),
      },
      poster: faker.helpers.arrayElement([
        faker.string.alpha({ length: { min: 10, max: 20 } }),
        null,
      ]),
      progress: faker.helpers.arrayElement([
        { done: faker.number.int({ min: 0 }), total: faker.number.int({ min: 0 }) },
        null,
      ]),
      ...(faker.datatype.boolean()
        ? { reason: faker.string.alpha({ length: { min: 10, max: 20 } }) }
        : {}),
      releaseDay: faker.helpers.arrayElement([faker.date.past().toISOString().slice(0, 10), null]),
      requester: faker.helpers.arrayElement([
        faker.string.alpha({ length: { min: 10, max: 20 } }),
        null,
      ]),
      stage: faker.helpers.arrayElement([
        "pending",
        "approved",
        "searching",
        "downloading",
        "processing",
        "available",
        "denied",
      ] as const),
      unreleased: faker.datatype.boolean(),
      watchers: faker.number.int({ min: 0 }),
      workId: faker.helpers.arrayElement([faker.string.uuid(), null]),
    }),
  ),
  standing: {
    availability: faker.helpers.arrayElement(["none", "partly", "requested", "playable"] as const),
    ready: {
      items: faker.number.int({ min: 0 }),
      levels: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          key: faker.string.alpha({ length: { min: 10, max: 20 } }),
          label: faker.string.alpha({ length: { min: 10, max: 20 } }),
          number: faker.number.int(),
        }),
      ),
      playable: faker.number.int({ min: 0 }),
      released: faker.number.int({ min: 0 }),
    },
    releaseDay: faker.helpers.arrayElement([faker.date.past().toISOString().slice(0, 10), null]),
    request: faker.helpers.arrayElement([
      {
        delayed: faker.datatype.boolean(),
        following: faker.datatype.boolean(),
        gone: faker.datatype.boolean(),
        id: faker.string.uuid(),
        mine: faker.datatype.boolean(),
        progress: faker.helpers.arrayElement([
          { done: faker.number.int({ min: 0 }), total: faker.number.int({ min: 0 }) },
          null,
        ]),
        releaseDay: faker.helpers.arrayElement([
          faker.date.past().toISOString().slice(0, 10),
          null,
        ]),
        requester: faker.helpers.arrayElement([
          faker.string.alpha({ length: { min: 10, max: 20 } }),
          null,
        ]),
        stage: faker.helpers.arrayElement([
          "pending",
          "approved",
          "searching",
          "downloading",
          "processing",
          "available",
          "denied",
        ] as const),
        unreleased: faker.datatype.boolean(),
      },
      null,
    ]),
    unreleased: faker.datatype.boolean(),
    workId: faker.helpers.arrayElement([faker.string.uuid(), null]),
  },
  year: faker.helpers.arrayElement([faker.number.int(), null]),
  ...overrideResponse,
});

export const getGetMemberRequestsResponseMock = (
  overrideResponse: Partial<Extract<RequestsMemberRequests, object>> = {},
): RequestsMemberRequests => ({
  autoApprove: faker.datatype.boolean(),
  types: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
    default: faker.helpers.arrayElement([faker.number.int({ min: 0, max: 100 }), null]),
    limit: faker.helpers.arrayElement([faker.number.int({ min: 0, max: 100 }), null]),
    noun: {
      many: faker.string.alpha({ length: { min: 10, max: 20 } }),
      one: faker.string.alpha({ length: { min: 10, max: 20 } }),
    },
    override: faker.helpers.arrayElement([
      { weekly: faker.helpers.arrayElement([faker.number.int({ min: 0, max: 100 }), null]) },
      null,
    ]),
    used: faker.number.int({ min: 0 }),
  })),
  ...overrideResponse,
});

export const getUpdateMemberRequestsResponseMock = (
  overrideResponse: Partial<Extract<RequestsMemberRequests, object>> = {},
): RequestsMemberRequests => ({
  autoApprove: faker.datatype.boolean(),
  types: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
    default: faker.helpers.arrayElement([faker.number.int({ min: 0, max: 100 }), null]),
    limit: faker.helpers.arrayElement([faker.number.int({ min: 0, max: 100 }), null]),
    noun: {
      many: faker.string.alpha({ length: { min: 10, max: 20 } }),
      one: faker.string.alpha({ length: { min: 10, max: 20 } }),
    },
    override: faker.helpers.arrayElement([
      { weekly: faker.helpers.arrayElement([faker.number.int({ min: 0, max: 100 }), null]) },
      null,
    ]),
    used: faker.number.int({ min: 0 }),
  })),
  ...overrideResponse,
});

export const getListRequestsResponseMock = (
  overrideResponse: Partial<Extract<RequestsAdminPage, object>> = {},
): RequestsAdminPage => ({
  counts: {
    available: faker.number.int({ min: 0 }),
    delayed: faker.number.int({ min: 0 }),
    denied: faker.number.int({ min: 0 }),
    inProgress: faker.number.int({ min: 0 }),
    pending: faker.number.int({ min: 0 }),
  },
  ...(faker.datatype.boolean()
    ? { next: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  rows: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    approval: faker.helpers.arrayElement([
      faker.helpers.arrayElement(["admin", "auto", "own", "library"] as const),
      null,
    ]),
    availableAt: faker.helpers.arrayElement([
      faker.date.past().toISOString().slice(0, 19) + "Z",
      null,
    ]),
    blocked: faker.helpers.arrayElement([
      faker.helpers.arrayElement(["type_off", "no_root"] as const),
      null,
    ]),
    contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
    decidedAt: faker.helpers.arrayElement([
      faker.date.past().toISOString().slice(0, 19) + "Z",
      null,
    ]),
    decidedBy: faker.helpers.arrayElement([
      faker.string.alpha({ length: { min: 10, max: 20 } }),
      null,
    ]),
    delayed: faker.datatype.boolean(),
    delayedWhy: faker.helpers.arrayElements(["no_file", "failed", "unmonitored"] as const),
    future: faker.datatype.boolean(),
    gone: faker.datatype.boolean(),
    id: faker.string.uuid(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    levels: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
      () => ({
        key: faker.string.alpha({ length: { min: 10, max: 20 } }),
        label: faker.string.alpha({ length: { min: 10, max: 20 } }),
        progress: faker.helpers.arrayElement([
          { done: faker.number.int({ min: 0 }), total: faker.number.int({ min: 0 }) },
          null,
        ]),
        stage: faker.helpers.arrayElement([
          "pending",
          "approved",
          "searching",
          "downloading",
          "processing",
          "available",
          "denied",
        ] as const),
      }),
    ),
    madeAt: faker.date.past().toISOString().slice(0, 19) + "Z",
    ...(faker.datatype.boolean()
      ? { note: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    picks: {
      items: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          in: faker.helpers.arrayElement([
            {
              key: faker.string.alpha({ length: { min: 10, max: 20 } }),
              label: faker.string.alpha({ length: { min: 10, max: 20 } }),
            },
            null,
          ]),
          key: faker.string.alpha({ length: { min: 10, max: 20 } }),
          label: faker.string.alpha({ length: { min: 10, max: 20 } }),
        }),
      ),
      levels: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          key: faker.string.alpha({ length: { min: 10, max: 20 } }),
          label: faker.string.alpha({ length: { min: 10, max: 20 } }),
        }),
      ),
    },
    poster: faker.helpers.arrayElement([
      faker.string.alpha({ length: { min: 10, max: 20 } }),
      null,
    ]),
    progress: faker.helpers.arrayElement([
      { done: faker.number.int({ min: 0 }), total: faker.number.int({ min: 0 }) },
      null,
    ]),
    ...(faker.datatype.boolean()
      ? { reason: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    releaseDay: faker.helpers.arrayElement([faker.date.past().toISOString().slice(0, 10), null]),
    requester: faker.helpers.arrayElement([
      {
        disabled: faker.datatype.boolean(),
        id: faker.string.uuid(),
        name: faker.string.alpha({ length: { min: 10, max: 20 } }),
      },
      null,
    ]),
    stage: faker.helpers.arrayElement([
      "pending",
      "approved",
      "searching",
      "downloading",
      "processing",
      "available",
      "denied",
    ] as const),
    unreleased: faker.datatype.boolean(),
    watchers: faker.number.int({ min: 0 }),
    workId: faker.helpers.arrayElement([faker.string.uuid(), null]),
  })),
  ...overrideResponse,
});

export const getApproveRequestsResponseMock = (
  overrideResponse: Partial<Extract<RequestsOutcomes, object>> = {},
): RequestsOutcomes => ({
  results: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      id: faker.string.uuid(),
      outcome: faker.helpers.arrayElement([
        "approved",
        "denied",
        "deleted",
        "not_pending",
        "not_found",
        "type_off",
        "no_root",
        "catalog_unreachable",
      ] as const),
    }),
  ),
  ...overrideResponse,
});

export const getDeleteRequestsResponseMock = (
  overrideResponse: Partial<Extract<RequestsOutcomes, object>> = {},
): RequestsOutcomes => ({
  results: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      id: faker.string.uuid(),
      outcome: faker.helpers.arrayElement([
        "approved",
        "denied",
        "deleted",
        "not_pending",
        "not_found",
        "type_off",
        "no_root",
        "catalog_unreachable",
      ] as const),
    }),
  ),
  ...overrideResponse,
});

export const getDenyRequestsResponseMock = (
  overrideResponse: Partial<Extract<RequestsOutcomes, object>> = {},
): RequestsOutcomes => ({
  results: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      id: faker.string.uuid(),
      outcome: faker.helpers.arrayElement([
        "approved",
        "denied",
        "deleted",
        "not_pending",
        "not_found",
        "type_off",
        "no_root",
        "catalog_unreachable",
      ] as const),
    }),
  ),
  ...overrideResponse,
});

export const getGetRequestSettingsResponseSettingDurationFieldMock = (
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

export const getGetRequestSettingsResponseSettingCountFieldMock = (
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

export const getGetRequestSettingsResponseSettingChoiceFieldMock = (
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

export const getGetRequestSettingsResponseSettingWindowFieldMock = (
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

export const getGetRequestSettingsResponseSettingListenFieldMock = (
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

export const getGetRequestSettingsResponseSettingSwitchFieldMock = (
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

export const getGetRequestSettingsResponseSettingRateFieldMock = (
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

export const getGetRequestSettingsResponseSettingAddressFieldMock = (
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

export const getGetRequestSettingsResponseSettingFolderFieldMock = (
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

export const getGetRequestSettingsResponseSettingFileFieldMock = (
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

export const getGetRequestSettingsResponseSettingSpaceFieldMock = (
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

export const getGetRequestSettingsResponseSettingTemplateFieldMock = (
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

export const getGetRequestSettingsResponseSettingListFieldMock = (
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

export const getGetRequestSettingsResponseSettingSizeFieldMock = (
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

export const getGetRequestSettingsResponseSettingIPFieldMock = (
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

export const getGetRequestSettingsResponseSettingLimitFieldMock = (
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

export const getGetRequestSettingsResponseSettingZoneFieldMock = (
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

export const getGetRequestSettingsResponseMock = (
  overrideResponse: Partial<Extract<RequestsRequestSettings, object>> = {},
): RequestsRequestSettings => ({
  settings: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.helpers.arrayElement([
      { ...getGetRequestSettingsResponseSettingDurationFieldMock() },
      { ...getGetRequestSettingsResponseSettingCountFieldMock() },
      { ...getGetRequestSettingsResponseSettingChoiceFieldMock() },
      { ...getGetRequestSettingsResponseSettingWindowFieldMock() },
      { ...getGetRequestSettingsResponseSettingListenFieldMock() },
      { ...getGetRequestSettingsResponseSettingSwitchFieldMock() },
      { ...getGetRequestSettingsResponseSettingRateFieldMock() },
      { ...getGetRequestSettingsResponseSettingAddressFieldMock() },
      { ...getGetRequestSettingsResponseSettingFolderFieldMock() },
      { ...getGetRequestSettingsResponseSettingFileFieldMock() },
      { ...getGetRequestSettingsResponseSettingSpaceFieldMock() },
      { ...getGetRequestSettingsResponseSettingTemplateFieldMock() },
      { ...getGetRequestSettingsResponseSettingListFieldMock() },
      { ...getGetRequestSettingsResponseSettingSizeFieldMock() },
      { ...getGetRequestSettingsResponseSettingIPFieldMock() },
      { ...getGetRequestSettingsResponseSettingLimitFieldMock() },
      { ...getGetRequestSettingsResponseSettingZoneFieldMock() },
    ]),
  ),
  ...overrideResponse,
});

export const getUpdateRequestSettingsResponseSettingDurationFieldMock = (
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

export const getUpdateRequestSettingsResponseSettingCountFieldMock = (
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

export const getUpdateRequestSettingsResponseSettingChoiceFieldMock = (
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

export const getUpdateRequestSettingsResponseSettingWindowFieldMock = (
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

export const getUpdateRequestSettingsResponseSettingListenFieldMock = (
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

export const getUpdateRequestSettingsResponseSettingSwitchFieldMock = (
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

export const getUpdateRequestSettingsResponseSettingRateFieldMock = (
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

export const getUpdateRequestSettingsResponseSettingAddressFieldMock = (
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

export const getUpdateRequestSettingsResponseSettingFolderFieldMock = (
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

export const getUpdateRequestSettingsResponseSettingFileFieldMock = (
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

export const getUpdateRequestSettingsResponseSettingSpaceFieldMock = (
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

export const getUpdateRequestSettingsResponseSettingTemplateFieldMock = (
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

export const getUpdateRequestSettingsResponseSettingListFieldMock = (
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

export const getUpdateRequestSettingsResponseSettingSizeFieldMock = (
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

export const getUpdateRequestSettingsResponseSettingIPFieldMock = (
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

export const getUpdateRequestSettingsResponseSettingLimitFieldMock = (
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

export const getUpdateRequestSettingsResponseSettingZoneFieldMock = (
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

export const getUpdateRequestSettingsResponseMock = (
  overrideResponse: Partial<Extract<RequestsRequestSettings, object>> = {},
): RequestsRequestSettings => ({
  settings: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.helpers.arrayElement([
      { ...getUpdateRequestSettingsResponseSettingDurationFieldMock() },
      { ...getUpdateRequestSettingsResponseSettingCountFieldMock() },
      { ...getUpdateRequestSettingsResponseSettingChoiceFieldMock() },
      { ...getUpdateRequestSettingsResponseSettingWindowFieldMock() },
      { ...getUpdateRequestSettingsResponseSettingListenFieldMock() },
      { ...getUpdateRequestSettingsResponseSettingSwitchFieldMock() },
      { ...getUpdateRequestSettingsResponseSettingRateFieldMock() },
      { ...getUpdateRequestSettingsResponseSettingAddressFieldMock() },
      { ...getUpdateRequestSettingsResponseSettingFolderFieldMock() },
      { ...getUpdateRequestSettingsResponseSettingFileFieldMock() },
      { ...getUpdateRequestSettingsResponseSettingSpaceFieldMock() },
      { ...getUpdateRequestSettingsResponseSettingTemplateFieldMock() },
      { ...getUpdateRequestSettingsResponseSettingListFieldMock() },
      { ...getUpdateRequestSettingsResponseSettingSizeFieldMock() },
      { ...getUpdateRequestSettingsResponseSettingIPFieldMock() },
      { ...getUpdateRequestSettingsResponseSettingLimitFieldMock() },
      { ...getUpdateRequestSettingsResponseSettingZoneFieldMock() },
    ]),
  ),
  ...overrideResponse,
});

export const getListRequestUsageResponseMock = (
  overrideResponse: Partial<Extract<RequestsUsage, object>> = {},
): RequestsUsage => ({
  accounts: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      accountId: faker.string.uuid(),
      total: faker.number.int({ min: 0 }),
      types: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
          used: faker.number.int({ min: 0 }),
        }),
      ),
    }),
  ),
  ...overrideResponse,
});

export const getGetRequestResponseMock = (
  overrideResponse: Partial<Extract<RequestsDetail, object>> = {},
): RequestsDetail => ({
  approval: faker.helpers.arrayElement([
    faker.helpers.arrayElement(["admin", "auto", "own", "library"] as const),
    null,
  ]),
  availableAt: faker.helpers.arrayElement([
    faker.date.past().toISOString().slice(0, 19) + "Z",
    null,
  ]),
  blocked: faker.helpers.arrayElement([
    faker.helpers.arrayElement(["type_off", "no_root"] as const),
    null,
  ]),
  contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
  decidedAt: faker.helpers.arrayElement([faker.date.past().toISOString().slice(0, 19) + "Z", null]),
  decidedBy: faker.helpers.arrayElement([
    faker.string.alpha({ length: { min: 10, max: 20 } }),
    null,
  ]),
  defaults: {
    profileId: faker.helpers.arrayElement([faker.string.uuid(), null]),
    rootId: faker.helpers.arrayElement([faker.string.uuid(), null]),
  },
  delayed: faker.datatype.boolean(),
  delayedWhy: faker.helpers.arrayElements(["no_file", "failed", "unmonitored"] as const),
  future: faker.datatype.boolean(),
  gone: faker.datatype.boolean(),
  gonePicks: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      key: faker.string.alpha({ length: { min: 10, max: 20 } }),
      label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    }),
  ),
  id: faker.string.uuid(),
  inLibrary: faker.datatype.boolean(),
  key: faker.string.alpha({ length: { min: 10, max: 20 } }),
  label: faker.string.alpha({ length: { min: 10, max: 20 } }),
  levels: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      key: faker.string.alpha({ length: { min: 10, max: 20 } }),
      label: faker.string.alpha({ length: { min: 10, max: 20 } }),
      progress: faker.helpers.arrayElement([
        { done: faker.number.int({ min: 0 }), total: faker.number.int({ min: 0 }) },
        null,
      ]),
      stage: faker.helpers.arrayElement([
        "pending",
        "approved",
        "searching",
        "downloading",
        "processing",
        "available",
        "denied",
      ] as const),
    }),
  ),
  madeAt: faker.date.past().toISOString().slice(0, 19) + "Z",
  ...(faker.datatype.boolean()
    ? { note: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  picks: {
    items: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
      () => ({
        in: faker.helpers.arrayElement([
          {
            key: faker.string.alpha({ length: { min: 10, max: 20 } }),
            label: faker.string.alpha({ length: { min: 10, max: 20 } }),
          },
          null,
        ]),
        key: faker.string.alpha({ length: { min: 10, max: 20 } }),
        label: faker.string.alpha({ length: { min: 10, max: 20 } }),
      }),
    ),
    levels: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
      () => ({
        key: faker.string.alpha({ length: { min: 10, max: 20 } }),
        label: faker.string.alpha({ length: { min: 10, max: 20 } }),
      }),
    ),
  },
  poster: faker.helpers.arrayElement([faker.string.alpha({ length: { min: 10, max: 20 } }), null]),
  progress: faker.helpers.arrayElement([
    { done: faker.number.int({ min: 0 }), total: faker.number.int({ min: 0 }) },
    null,
  ]),
  ...(faker.datatype.boolean()
    ? { reason: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  releaseDay: faker.helpers.arrayElement([faker.date.past().toISOString().slice(0, 10), null]),
  requester: faker.helpers.arrayElement([
    {
      disabled: faker.datatype.boolean(),
      id: faker.string.uuid(),
      name: faker.string.alpha({ length: { min: 10, max: 20 } }),
    },
    null,
  ]),
  searchItems: faker.number.int({ min: 0 }),
  stage: faker.helpers.arrayElement([
    "pending",
    "approved",
    "searching",
    "downloading",
    "processing",
    "available",
    "denied",
  ] as const),
  unreleased: faker.datatype.boolean(),
  watchers: faker.number.int({ min: 0 }),
  work: faker.helpers.arrayElement([
    {
      profileId: faker.helpers.arrayElement([faker.string.uuid(), null]),
      rootId: faker.helpers.arrayElement([faker.string.uuid(), null]),
    },
    null,
  ]),
  workId: faker.helpers.arrayElement([faker.string.uuid(), null]),
  ...overrideResponse,
});

export const getApproveRequestResponseMock = (
  overrideResponse: Partial<Extract<RequestsApproved, object>> = {},
): RequestsApproved => ({
  itemIds: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.string.uuid(),
  ),
  request: {
    approval: faker.helpers.arrayElement([
      faker.helpers.arrayElement(["admin", "auto", "own", "library"] as const),
      null,
    ]),
    availableAt: faker.helpers.arrayElement([
      faker.date.past().toISOString().slice(0, 19) + "Z",
      null,
    ]),
    blocked: faker.helpers.arrayElement([
      faker.helpers.arrayElement(["type_off", "no_root"] as const),
      null,
    ]),
    contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
    decidedAt: faker.helpers.arrayElement([
      faker.date.past().toISOString().slice(0, 19) + "Z",
      null,
    ]),
    decidedBy: faker.helpers.arrayElement([
      faker.string.alpha({ length: { min: 10, max: 20 } }),
      null,
    ]),
    delayed: faker.datatype.boolean(),
    delayedWhy: faker.helpers.arrayElements(["no_file", "failed", "unmonitored"] as const),
    future: faker.datatype.boolean(),
    gone: faker.datatype.boolean(),
    id: faker.string.uuid(),
    key: faker.string.alpha({ length: { min: 10, max: 20 } }),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    levels: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
      () => ({
        key: faker.string.alpha({ length: { min: 10, max: 20 } }),
        label: faker.string.alpha({ length: { min: 10, max: 20 } }),
        progress: faker.helpers.arrayElement([
          { done: faker.number.int({ min: 0 }), total: faker.number.int({ min: 0 }) },
          null,
        ]),
        stage: faker.helpers.arrayElement([
          "pending",
          "approved",
          "searching",
          "downloading",
          "processing",
          "available",
          "denied",
        ] as const),
      }),
    ),
    madeAt: faker.date.past().toISOString().slice(0, 19) + "Z",
    ...(faker.datatype.boolean()
      ? { note: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    picks: {
      items: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          in: faker.helpers.arrayElement([
            {
              key: faker.string.alpha({ length: { min: 10, max: 20 } }),
              label: faker.string.alpha({ length: { min: 10, max: 20 } }),
            },
            null,
          ]),
          key: faker.string.alpha({ length: { min: 10, max: 20 } }),
          label: faker.string.alpha({ length: { min: 10, max: 20 } }),
        }),
      ),
      levels: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => ({
          key: faker.string.alpha({ length: { min: 10, max: 20 } }),
          label: faker.string.alpha({ length: { min: 10, max: 20 } }),
        }),
      ),
    },
    poster: faker.helpers.arrayElement([
      faker.string.alpha({ length: { min: 10, max: 20 } }),
      null,
    ]),
    progress: faker.helpers.arrayElement([
      { done: faker.number.int({ min: 0 }), total: faker.number.int({ min: 0 }) },
      null,
    ]),
    ...(faker.datatype.boolean()
      ? { reason: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    releaseDay: faker.helpers.arrayElement([faker.date.past().toISOString().slice(0, 10), null]),
    requester: faker.helpers.arrayElement([
      {
        disabled: faker.datatype.boolean(),
        id: faker.string.uuid(),
        name: faker.string.alpha({ length: { min: 10, max: 20 } }),
      },
      null,
    ]),
    stage: faker.helpers.arrayElement([
      "pending",
      "approved",
      "searching",
      "downloading",
      "processing",
      "available",
      "denied",
    ] as const),
    unreleased: faker.datatype.boolean(),
    watchers: faker.number.int({ min: 0 }),
    workId: faker.helpers.arrayElement([faker.string.uuid(), null]),
  },
  workId: faker.string.uuid(),
  ...overrideResponse,
});

export const getListMemberLibraryMockHandler = (
  overrideResponse?:
    | RequestsLibraryPage
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<RequestsLibraryPage> | RequestsLibraryPage),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/account/library",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getListMemberLibraryResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getListMyRequestsMockHandler = (
  overrideResponse?:
    | RequestsMemberPage
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<RequestsMemberPage> | RequestsMemberPage),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/account/requests",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getListMyRequestsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getMakeRequestMockHandler = (
  overrideResponse?:
    | RequestsMade
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<RequestsMade> | RequestsMade),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/account/requests",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getMakeRequestResponseMock(),
        { status: 201 },
      );
    },
    options,
  );
};

export const getSetMyRequestEmailsMockHandler = (
  overrideResponse?:
    | void
    | ((info: Parameters<Parameters<typeof http.put>[1]>[0]) => Promise<void> | void),
  options?: RequestHandlerOptions,
) => {
  return http.put(
    "*/api/v1/account/requests/emails",
    async (info: Parameters<Parameters<typeof http.put>[1]>[0]) => {
      if (typeof overrideResponse === "function") {
        await overrideResponse(info);
      }

      return new HttpResponse(null, { status: 204 });
    },
    options,
  );
};

export const getSearchRequestableMockHandler = (
  overrideResponse?:
    | RequestsSearchResults
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<RequestsSearchResults> | RequestsSearchResults),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/account/requests/search",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getSearchRequestableResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getGetMyRequestsStatusMockHandler = (
  overrideResponse?:
    | RequestsMemberStatus
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<RequestsMemberStatus> | RequestsMemberStatus),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/account/requests/status",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getGetMyRequestsStatusResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getCancelRequestMockHandler = (
  overrideResponse?:
    | void
    | ((info: Parameters<Parameters<typeof http.delete>[1]>[0]) => Promise<void> | void),
  options?: RequestHandlerOptions,
) => {
  return http.delete(
    "*/api/v1/account/requests/:id",
    async (info: Parameters<Parameters<typeof http.delete>[1]>[0]) => {
      if (typeof overrideResponse === "function") {
        await overrideResponse(info);
      }

      return new HttpResponse(null, { status: 204 });
    },
    options,
  );
};

export const getGetMyRequestMockHandler = (
  overrideResponse?:
    | RequestsMemberRequest
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<RequestsMemberRequest> | RequestsMemberRequest),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/account/requests/:id",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getGetMyRequestResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getUnfollowRequestMockHandler = (
  overrideResponse?:
    | void
    | ((info: Parameters<Parameters<typeof http.delete>[1]>[0]) => Promise<void> | void),
  options?: RequestHandlerOptions,
) => {
  return http.delete(
    "*/api/v1/account/requests/:id/following",
    async (info: Parameters<Parameters<typeof http.delete>[1]>[0]) => {
      if (typeof overrideResponse === "function") {
        await overrideResponse(info);
      }

      return new HttpResponse(null, { status: 204 });
    },
    options,
  );
};

export const getFollowRequestMockHandler = (
  overrideResponse?:
    | void
    | ((info: Parameters<Parameters<typeof http.put>[1]>[0]) => Promise<void> | void),
  options?: RequestHandlerOptions,
) => {
  return http.put(
    "*/api/v1/account/requests/:id/following",
    async (info: Parameters<Parameters<typeof http.put>[1]>[0]) => {
      if (typeof overrideResponse === "function") {
        await overrideResponse(info);
      }

      return new HttpResponse(null, { status: 204 });
    },
    options,
  );
};

export const getGetMemberWorkMockHandler = (
  overrideResponse?:
    | RequestsMemberWork
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<RequestsMemberWork> | RequestsMemberWork),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/account/works/:contentType/:key",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getGetMemberWorkResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getGetMemberRequestsMockHandler = (
  overrideResponse?:
    | RequestsMemberRequests
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<RequestsMemberRequests> | RequestsMemberRequests),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/accounts/:id/requests",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getGetMemberRequestsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getUpdateMemberRequestsMockHandler = (
  overrideResponse?:
    | RequestsMemberRequests
    | ((
        info: Parameters<Parameters<typeof http.put>[1]>[0],
      ) => Promise<RequestsMemberRequests> | RequestsMemberRequests),
  options?: RequestHandlerOptions,
) => {
  return http.put(
    "*/api/v1/accounts/:id/requests",
    async (info: Parameters<Parameters<typeof http.put>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getUpdateMemberRequestsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getListRequestsMockHandler = (
  overrideResponse?:
    | RequestsAdminPage
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<RequestsAdminPage> | RequestsAdminPage),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/requests",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getListRequestsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getApproveRequestsMockHandler = (
  overrideResponse?:
    | RequestsOutcomes
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<RequestsOutcomes> | RequestsOutcomes),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/requests/approve",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getApproveRequestsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getDeleteRequestsMockHandler = (
  overrideResponse?:
    | RequestsOutcomes
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<RequestsOutcomes> | RequestsOutcomes),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/requests/delete",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getDeleteRequestsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getDenyRequestsMockHandler = (
  overrideResponse?:
    | RequestsOutcomes
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<RequestsOutcomes> | RequestsOutcomes),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/requests/deny",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getDenyRequestsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getGetRequestSettingsMockHandler = (
  overrideResponse?:
    | RequestsRequestSettings
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<RequestsRequestSettings> | RequestsRequestSettings),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/requests/settings",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getGetRequestSettingsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getUpdateRequestSettingsMockHandler = (
  overrideResponse?:
    | RequestsRequestSettings
    | ((
        info: Parameters<Parameters<typeof http.put>[1]>[0],
      ) => Promise<RequestsRequestSettings> | RequestsRequestSettings),
  options?: RequestHandlerOptions,
) => {
  return http.put(
    "*/api/v1/requests/settings",
    async (info: Parameters<Parameters<typeof http.put>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getUpdateRequestSettingsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getListRequestUsageMockHandler = (
  overrideResponse?:
    | RequestsUsage
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<RequestsUsage> | RequestsUsage),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/requests/usage",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getListRequestUsageResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getDeleteRequestMockHandler = (
  overrideResponse?:
    | void
    | ((info: Parameters<Parameters<typeof http.delete>[1]>[0]) => Promise<void> | void),
  options?: RequestHandlerOptions,
) => {
  return http.delete(
    "*/api/v1/requests/:id",
    async (info: Parameters<Parameters<typeof http.delete>[1]>[0]) => {
      if (typeof overrideResponse === "function") {
        await overrideResponse(info);
      }

      return new HttpResponse(null, { status: 204 });
    },
    options,
  );
};

export const getGetRequestMockHandler = (
  overrideResponse?:
    | RequestsDetail
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<RequestsDetail> | RequestsDetail),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/requests/:id",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getGetRequestResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getApproveRequestMockHandler = (
  overrideResponse?:
    | RequestsApproved
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<RequestsApproved> | RequestsApproved),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/requests/:id/approve",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getApproveRequestResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getDenyRequestMockHandler = (
  overrideResponse?:
    | void
    | ((info: Parameters<Parameters<typeof http.post>[1]>[0]) => Promise<void> | void),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/requests/:id/deny",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      if (typeof overrideResponse === "function") {
        await overrideResponse(info);
      }

      return new HttpResponse(null, { status: 204 });
    },
    options,
  );
};
export const getRequestsMock = () => [
  getListMemberLibraryMockHandler(),
  getListMyRequestsMockHandler(),
  getMakeRequestMockHandler(),
  getSetMyRequestEmailsMockHandler(),
  getSearchRequestableMockHandler(),
  getGetMyRequestsStatusMockHandler(),
  getCancelRequestMockHandler(),
  getGetMyRequestMockHandler(),
  getUnfollowRequestMockHandler(),
  getFollowRequestMockHandler(),
  getGetMemberWorkMockHandler(),
  getGetMemberRequestsMockHandler(),
  getUpdateMemberRequestsMockHandler(),
  getListRequestsMockHandler(),
  getApproveRequestsMockHandler(),
  getDeleteRequestsMockHandler(),
  getDenyRequestsMockHandler(),
  getGetRequestSettingsMockHandler(),
  getUpdateRequestSettingsMockHandler(),
  getListRequestUsageMockHandler(),
  getDeleteRequestMockHandler(),
  getGetRequestMockHandler(),
  getApproveRequestMockHandler(),
  getDenyRequestMockHandler(),
];
