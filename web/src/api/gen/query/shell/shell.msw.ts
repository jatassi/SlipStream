import { faker } from "@faker-js/faker";

import { HttpResponse, http } from "msw";
import type { RequestHandlerOptions } from "msw";

import type { ShellCounts } from "../../model";

export const getGetCountsResponseMock = (
  overrideResponse: Partial<Extract<ShellCounts, object>> = {},
): ShellCounts => ({
  activity: faker.number.int({ min: 0 }),
  alerts: {
    conversions: faker.helpers.arrayElement([
      faker.helpers.arrayElement(["warn", "fail"] as const),
      null,
    ]),
    health: faker.helpers.arrayElement([
      faker.helpers.arrayElement(["warn", "fail"] as const),
      null,
    ]),
    nodes: faker.helpers.arrayElement([
      faker.helpers.arrayElement(["warn", "fail"] as const),
      null,
    ]),
    tasks: faker.helpers.arrayElement([
      faker.helpers.arrayElement(["warn", "fail"] as const),
      null,
    ]),
  },
  delayedRequests: faker.number.int({ min: 0 }),
  downloads: {
    allPaused: faker.datatype.boolean(),
    done: faker.number.int(),
    wanted: faker.number.int(),
  },
  pendingImports: faker.number.int({ min: 0 }),
  pendingRequests: faker.number.int({ min: 0 }),
  reconciling: faker.helpers.arrayElement([
    {
      nodes: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
        () => faker.string.alpha({ length: { min: 10, max: 20 } }),
      ),
      rehome: faker.datatype.boolean(),
      roots: faker.number.int({ min: 0 }),
    },
    null,
  ]),
  subtitleReports: {
    waiting: faker.number.int({ min: 0 }),
    work: faker.helpers.arrayElement([faker.string.uuid(), null]),
  },
  ...overrideResponse,
});

export const getGetCountsMockHandler = (
  overrideResponse?:
    | ShellCounts
    | ((info: Parameters<Parameters<typeof http.get>[1]>[0]) => Promise<ShellCounts> | ShellCounts),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/counts",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getGetCountsResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};
export const getShellMock = () => [getGetCountsMockHandler()];
