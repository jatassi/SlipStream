import { faker } from "@faker-js/faker";

import { HttpResponse, http } from "msw";
import type { RequestHandlerOptions } from "msw";

import type {
  TrashChosen,
  TrashFileNamesSet,
  TrashFirstRunSaved,
  TrashQualityProfiles,
  TrashReviewList,
  TrashStatus,
  TrashTargetAdded,
  TrashTrackingList,
} from "../../model";

export const getGetTrashGuidesResponseMock = (
  overrideResponse: Partial<Extract<TrashStatus, object>> = {},
): TrashStatus => ({
  changedHere: faker.number.int({ min: 0 }),
  checkedAt: faker.helpers.arrayElement([faker.date.past().toISOString().slice(0, 19) + "Z", null]),
  commit: faker.string.alpha({ length: { min: 10, max: 20 } }),
  date: faker.helpers.arrayElement([faker.date.past().toISOString().slice(0, 19) + "Z", null]),
  missing: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
    faker.string.alpha({ length: { min: 10, max: 20 } }),
  ),
  reviews: faker.number.int({ min: 0 }),
  tracked: {
    fileNames: faker.number.int({ min: 0 }),
    formats: faker.number.int({ min: 0 }),
    targets: faker.number.int({ min: 0 }),
  },
  ...overrideResponse,
});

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
        removed: faker.datatype.boolean(),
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

export const getAddTrashTargetResponseMock = (
  overrideResponse: Partial<Extract<TrashTargetAdded, object>> = {},
): TrashTargetAdded => ({
  impact: {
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
      removed: faker.datatype.boolean(),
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
  getSetTrashFileNamesMockHandler(),
  getSaveTrashFirstRunMockHandler(),
  getListTrashQualityProfilesMockHandler(),
  getListTrashReviewsMockHandler(),
  getChooseTrashReviewsMockHandler(),
  getAddTrashTargetMockHandler(),
  getListTrashTrackingMockHandler(),
  getStopTrashTrackingMockHandler(),
];
