import { faker } from "@faker-js/faker";

import { HttpResponse, http } from "msw";
import type { RequestHandlerOptions } from "msw";

import type {
  IntakeFoundOutputBody,
  IntakeResetLinksOutputBody,
  IntakeRowsOutputBody,
  IntakeRun,
} from "../../model";

export const getGetIntakeFoundResponseMock = (
  overrideResponse: Partial<Extract<IntakeFoundOutputBody, object>> = {},
): IntakeFoundOutputBody => ({
  nodes: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    account: faker.string.alpha({ length: { min: 10, max: 20 } }),
    name: faker.string.alpha({ length: { min: 10, max: 20 } }),
    node: faker.string.uuid(),
    paths: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() =>
      faker.string.alpha({ length: { min: 10, max: 20 } }),
    ),
  })),
  ...overrideResponse,
});

export const getCreateIntakeRunResponseMock = (
  overrideResponse: Partial<Extract<IntakeRun, object>> = {},
): IntakeRun => ({
  counts: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      kind: faker.string.alpha({ length: { min: 10, max: 20 } }),
      n: faker.number.int(),
      outcome: faker.helpers.arrayElement(["bring", "stay", "have"] as const),
    }),
  ),
  folders: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
      found: faker.number.int(),
      id: faker.number.int(),
      path: faker.string.alpha({ length: { min: 10, max: 20 } }),
      root: faker.helpers.arrayElement([faker.string.uuid(), null]),
      works: faker.number.int(),
    }),
  ),
  id: faker.string.uuid(),
  kinds: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    done: faker.number.int(),
    kind: faker.string.alpha({ length: { min: 10, max: 20 } }),
    total: faker.number.int(),
  })),
  node: faker.string.uuid(),
  ...(faker.datatype.boolean()
    ? { notResponding: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  path: faker.string.alpha({ length: { min: 10, max: 20 } }),
  people: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      admin: faker.datatype.boolean(),
      disabled: faker.datatype.boolean(),
      email: faker.string.alpha({ length: { min: 10, max: 20 } }),
      id: faker.number.int(),
      username: faker.string.alpha({ length: { min: 10, max: 20 } }),
      you: faker.datatype.boolean(),
    }),
  ),
  ...(faker.datatype.boolean()
    ? {
        plex: {
          id: faker.string.alpha({ length: { min: 10, max: 20 } }),
          name: faker.string.alpha({ length: { min: 10, max: 20 } }),
        },
      }
    : {}),
  profiles: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
      id: faker.number.int(),
      name: faker.string.alpha({ length: { min: 10, max: 20 } }),
      profile: faker.helpers.arrayElement([faker.string.uuid(), null]),
      works: faker.number.int(),
    }),
  ),
  ...(faker.datatype.boolean()
    ? { progress: { done: faker.number.int(), total: faker.number.int() } }
    : {}),
  ...(faker.datatype.boolean()
    ? {
        refusal: {
          code: faker.helpers.arrayElement([
            "not_v1",
            "v1_too_old",
            "v1_too_new",
            "v1_developer",
            "wal_without_shm",
            "unreadable",
          ] as const),
          text: faker.string.alpha({ length: { min: 10, max: 20 } }),
        },
      }
    : {}),
  roots: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    compared: faker.datatype.boolean(),
    contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    matched: faker.number.int(),
    path: faker.string.alpha({ length: { min: 10, max: 20 } }),
    root: faker.string.uuid(),
    ...(faker.datatype.boolean()
      ? { waiting: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    works: faker.number.int(),
  })),
  sent: faker.number.int(),
  ...(faker.datatype.boolean()
    ? { snapshotAt: faker.date.past().toISOString().slice(0, 19) + "Z" }
    : {}),
  source: faker.helpers.arrayElement(["slipstream-v1"] as const),
  state: faker.helpers.arrayElement([
    "reading",
    "refused",
    "fetching",
    "ready",
    "bringing-in",
    "brought-in",
  ] as const),
  unsent: faker.number.int(),
  ...overrideResponse,
});

export const getGetCurrentIntakeRunResponseMock = (
  overrideResponse: Partial<Extract<IntakeRun, object>> = {},
): IntakeRun => ({
  counts: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      kind: faker.string.alpha({ length: { min: 10, max: 20 } }),
      n: faker.number.int(),
      outcome: faker.helpers.arrayElement(["bring", "stay", "have"] as const),
    }),
  ),
  folders: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
      found: faker.number.int(),
      id: faker.number.int(),
      path: faker.string.alpha({ length: { min: 10, max: 20 } }),
      root: faker.helpers.arrayElement([faker.string.uuid(), null]),
      works: faker.number.int(),
    }),
  ),
  id: faker.string.uuid(),
  kinds: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    done: faker.number.int(),
    kind: faker.string.alpha({ length: { min: 10, max: 20 } }),
    total: faker.number.int(),
  })),
  node: faker.string.uuid(),
  ...(faker.datatype.boolean()
    ? { notResponding: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  path: faker.string.alpha({ length: { min: 10, max: 20 } }),
  people: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      admin: faker.datatype.boolean(),
      disabled: faker.datatype.boolean(),
      email: faker.string.alpha({ length: { min: 10, max: 20 } }),
      id: faker.number.int(),
      username: faker.string.alpha({ length: { min: 10, max: 20 } }),
      you: faker.datatype.boolean(),
    }),
  ),
  ...(faker.datatype.boolean()
    ? {
        plex: {
          id: faker.string.alpha({ length: { min: 10, max: 20 } }),
          name: faker.string.alpha({ length: { min: 10, max: 20 } }),
        },
      }
    : {}),
  profiles: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
      id: faker.number.int(),
      name: faker.string.alpha({ length: { min: 10, max: 20 } }),
      profile: faker.helpers.arrayElement([faker.string.uuid(), null]),
      works: faker.number.int(),
    }),
  ),
  ...(faker.datatype.boolean()
    ? { progress: { done: faker.number.int(), total: faker.number.int() } }
    : {}),
  ...(faker.datatype.boolean()
    ? {
        refusal: {
          code: faker.helpers.arrayElement([
            "not_v1",
            "v1_too_old",
            "v1_too_new",
            "v1_developer",
            "wal_without_shm",
            "unreadable",
          ] as const),
          text: faker.string.alpha({ length: { min: 10, max: 20 } }),
        },
      }
    : {}),
  roots: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    compared: faker.datatype.boolean(),
    contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    matched: faker.number.int(),
    path: faker.string.alpha({ length: { min: 10, max: 20 } }),
    root: faker.string.uuid(),
    ...(faker.datatype.boolean()
      ? { waiting: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    works: faker.number.int(),
  })),
  sent: faker.number.int(),
  ...(faker.datatype.boolean()
    ? { snapshotAt: faker.date.past().toISOString().slice(0, 19) + "Z" }
    : {}),
  source: faker.helpers.arrayElement(["slipstream-v1"] as const),
  state: faker.helpers.arrayElement([
    "reading",
    "refused",
    "fetching",
    "ready",
    "bringing-in",
    "brought-in",
  ] as const),
  unsent: faker.number.int(),
  ...overrideResponse,
});

export const getPatchIntakeRunResponseMock = (
  overrideResponse: Partial<Extract<IntakeRun, object>> = {},
): IntakeRun => ({
  counts: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      kind: faker.string.alpha({ length: { min: 10, max: 20 } }),
      n: faker.number.int(),
      outcome: faker.helpers.arrayElement(["bring", "stay", "have"] as const),
    }),
  ),
  folders: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
      found: faker.number.int(),
      id: faker.number.int(),
      path: faker.string.alpha({ length: { min: 10, max: 20 } }),
      root: faker.helpers.arrayElement([faker.string.uuid(), null]),
      works: faker.number.int(),
    }),
  ),
  id: faker.string.uuid(),
  kinds: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    done: faker.number.int(),
    kind: faker.string.alpha({ length: { min: 10, max: 20 } }),
    total: faker.number.int(),
  })),
  node: faker.string.uuid(),
  ...(faker.datatype.boolean()
    ? { notResponding: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  path: faker.string.alpha({ length: { min: 10, max: 20 } }),
  people: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      admin: faker.datatype.boolean(),
      disabled: faker.datatype.boolean(),
      email: faker.string.alpha({ length: { min: 10, max: 20 } }),
      id: faker.number.int(),
      username: faker.string.alpha({ length: { min: 10, max: 20 } }),
      you: faker.datatype.boolean(),
    }),
  ),
  ...(faker.datatype.boolean()
    ? {
        plex: {
          id: faker.string.alpha({ length: { min: 10, max: 20 } }),
          name: faker.string.alpha({ length: { min: 10, max: 20 } }),
        },
      }
    : {}),
  profiles: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
      id: faker.number.int(),
      name: faker.string.alpha({ length: { min: 10, max: 20 } }),
      profile: faker.helpers.arrayElement([faker.string.uuid(), null]),
      works: faker.number.int(),
    }),
  ),
  ...(faker.datatype.boolean()
    ? { progress: { done: faker.number.int(), total: faker.number.int() } }
    : {}),
  ...(faker.datatype.boolean()
    ? {
        refusal: {
          code: faker.helpers.arrayElement([
            "not_v1",
            "v1_too_old",
            "v1_too_new",
            "v1_developer",
            "wal_without_shm",
            "unreadable",
          ] as const),
          text: faker.string.alpha({ length: { min: 10, max: 20 } }),
        },
      }
    : {}),
  roots: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    compared: faker.datatype.boolean(),
    contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    matched: faker.number.int(),
    path: faker.string.alpha({ length: { min: 10, max: 20 } }),
    root: faker.string.uuid(),
    ...(faker.datatype.boolean()
      ? { waiting: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    works: faker.number.int(),
  })),
  sent: faker.number.int(),
  ...(faker.datatype.boolean()
    ? { snapshotAt: faker.date.past().toISOString().slice(0, 19) + "Z" }
    : {}),
  source: faker.helpers.arrayElement(["slipstream-v1"] as const),
  state: faker.helpers.arrayElement([
    "reading",
    "refused",
    "fetching",
    "ready",
    "bringing-in",
    "brought-in",
  ] as const),
  unsent: faker.number.int(),
  ...overrideResponse,
});

export const getSendIntakeResetLinksResponseMock = (
  overrideResponse: Partial<Extract<IntakeResetLinksOutputBody, object>> = {},
): IntakeResetLinksOutputBody => ({
  batch: faker.string.uuid(),
  lifetime: faker.number.int(),
  links: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    account: faker.string.uuid(),
    email: faker.internet.email(),
    expiresAt: faker.date.past().toISOString().slice(0, 19) + "Z",
    name: faker.string.alpha({ length: { min: 10, max: 20 } }),
    url: faker.internet.url(),
  })),
  mail: faker.datatype.boolean(),
  ...overrideResponse,
});

export const getListIntakeRowsResponseMock = (
  overrideResponse: Partial<Extract<IntakeRowsOutputBody, object>> = {},
): IntakeRowsOutputBody => ({
  ...(faker.datatype.boolean()
    ? { next: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  rows: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    ...(faker.datatype.boolean()
      ? { folder: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    kind: faker.string.alpha({ length: { min: 10, max: 20 } }),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    outcome: faker.helpers.arrayElement(["bring", "stay", "have"] as const),
    ...(faker.datatype.boolean()
      ? {
          reason: {
            code: faker.string.alpha({ length: { min: 10, max: 20 } }),
            text: faker.string.alpha({ length: { min: 10, max: 20 } }),
          },
        }
      : {}),
    sourceId: faker.string.alpha({ length: { min: 10, max: 20 } }),
  })),
  ...overrideResponse,
});

export const getStartIntakeRunResponseMock = (
  overrideResponse: Partial<Extract<IntakeRun, object>> = {},
): IntakeRun => ({
  counts: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      kind: faker.string.alpha({ length: { min: 10, max: 20 } }),
      n: faker.number.int(),
      outcome: faker.helpers.arrayElement(["bring", "stay", "have"] as const),
    }),
  ),
  folders: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
      found: faker.number.int(),
      id: faker.number.int(),
      path: faker.string.alpha({ length: { min: 10, max: 20 } }),
      root: faker.helpers.arrayElement([faker.string.uuid(), null]),
      works: faker.number.int(),
    }),
  ),
  id: faker.string.uuid(),
  kinds: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    done: faker.number.int(),
    kind: faker.string.alpha({ length: { min: 10, max: 20 } }),
    total: faker.number.int(),
  })),
  node: faker.string.uuid(),
  ...(faker.datatype.boolean()
    ? { notResponding: faker.string.alpha({ length: { min: 10, max: 20 } }) }
    : {}),
  path: faker.string.alpha({ length: { min: 10, max: 20 } }),
  people: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      admin: faker.datatype.boolean(),
      disabled: faker.datatype.boolean(),
      email: faker.string.alpha({ length: { min: 10, max: 20 } }),
      id: faker.number.int(),
      username: faker.string.alpha({ length: { min: 10, max: 20 } }),
      you: faker.datatype.boolean(),
    }),
  ),
  ...(faker.datatype.boolean()
    ? {
        plex: {
          id: faker.string.alpha({ length: { min: 10, max: 20 } }),
          name: faker.string.alpha({ length: { min: 10, max: 20 } }),
        },
      }
    : {}),
  profiles: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
      id: faker.number.int(),
      name: faker.string.alpha({ length: { min: 10, max: 20 } }),
      profile: faker.helpers.arrayElement([faker.string.uuid(), null]),
      works: faker.number.int(),
    }),
  ),
  ...(faker.datatype.boolean()
    ? { progress: { done: faker.number.int(), total: faker.number.int() } }
    : {}),
  ...(faker.datatype.boolean()
    ? {
        refusal: {
          code: faker.helpers.arrayElement([
            "not_v1",
            "v1_too_old",
            "v1_too_new",
            "v1_developer",
            "wal_without_shm",
            "unreadable",
          ] as const),
          text: faker.string.alpha({ length: { min: 10, max: 20 } }),
        },
      }
    : {}),
  roots: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    compared: faker.datatype.boolean(),
    contentType: faker.string.alpha({ length: { min: 10, max: 20 } }),
    label: faker.string.alpha({ length: { min: 10, max: 20 } }),
    matched: faker.number.int(),
    path: faker.string.alpha({ length: { min: 10, max: 20 } }),
    root: faker.string.uuid(),
    ...(faker.datatype.boolean()
      ? { waiting: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    works: faker.number.int(),
  })),
  sent: faker.number.int(),
  ...(faker.datatype.boolean()
    ? { snapshotAt: faker.date.past().toISOString().slice(0, 19) + "Z" }
    : {}),
  source: faker.helpers.arrayElement(["slipstream-v1"] as const),
  state: faker.helpers.arrayElement([
    "reading",
    "refused",
    "fetching",
    "ready",
    "bringing-in",
    "brought-in",
  ] as const),
  unsent: faker.number.int(),
  ...overrideResponse,
});

export const getGetIntakeFoundMockHandler = (
  overrideResponse?:
    | IntakeFoundOutputBody
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<IntakeFoundOutputBody> | IntakeFoundOutputBody),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/intake/found",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getGetIntakeFoundResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getCreateIntakeRunMockHandler = (
  overrideResponse?:
    | IntakeRun
    | ((info: Parameters<Parameters<typeof http.post>[1]>[0]) => Promise<IntakeRun> | IntakeRun),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/intake/runs",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getCreateIntakeRunResponseMock(),
        { status: 201 },
      );
    },
    options,
  );
};

export const getGetCurrentIntakeRunMockHandler = (
  overrideResponse?:
    | IntakeRun
    | ((info: Parameters<Parameters<typeof http.get>[1]>[0]) => Promise<IntakeRun> | IntakeRun),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/intake/runs/current",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getGetCurrentIntakeRunResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getDiscardIntakeRunMockHandler = (
  overrideResponse?:
    | void
    | ((info: Parameters<Parameters<typeof http.delete>[1]>[0]) => Promise<void> | void),
  options?: RequestHandlerOptions,
) => {
  return http.delete(
    "*/api/v1/intake/runs/:id",
    async (info: Parameters<Parameters<typeof http.delete>[1]>[0]) => {
      if (typeof overrideResponse === "function") {
        await overrideResponse(info);
      }

      return new HttpResponse(null, { status: 204 });
    },
    options,
  );
};

export const getPatchIntakeRunMockHandler = (
  overrideResponse?:
    | IntakeRun
    | ((info: Parameters<Parameters<typeof http.patch>[1]>[0]) => Promise<IntakeRun> | IntakeRun),
  options?: RequestHandlerOptions,
) => {
  return http.patch(
    "*/api/v1/intake/runs/:id",
    async (info: Parameters<Parameters<typeof http.patch>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getPatchIntakeRunResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getSendIntakeResetLinksMockHandler = (
  overrideResponse?:
    | IntakeResetLinksOutputBody
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<IntakeResetLinksOutputBody> | IntakeResetLinksOutputBody),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/intake/runs/:id/reset-links",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getSendIntakeResetLinksResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getListIntakeRowsMockHandler = (
  overrideResponse?:
    | IntakeRowsOutputBody
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<IntakeRowsOutputBody> | IntakeRowsOutputBody),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/intake/runs/:id/rows",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getListIntakeRowsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getStartIntakeRunMockHandler = (
  overrideResponse?:
    | IntakeRun
    | ((info: Parameters<Parameters<typeof http.post>[1]>[0]) => Promise<IntakeRun> | IntakeRun),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/intake/runs/:id/start",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getStartIntakeRunResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};
export const getIntakeMock = () => [
  getGetIntakeFoundMockHandler(),
  getCreateIntakeRunMockHandler(),
  getGetCurrentIntakeRunMockHandler(),
  getDiscardIntakeRunMockHandler(),
  getPatchIntakeRunMockHandler(),
  getSendIntakeResetLinksMockHandler(),
  getListIntakeRowsMockHandler(),
  getStartIntakeRunMockHandler(),
];
