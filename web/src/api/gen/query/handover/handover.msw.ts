import { faker } from "@faker-js/faker";

import { HttpResponse, http } from "msw";
import type { RequestHandlerOptions } from "msw";

import type { HandoverPreview, HandoverProgress, HandoverStarted } from "../../model";

export const getGetHandoverResponseMock = (
  overrideResponse: Partial<Extract<HandoverProgress, object>> = {},
): HandoverProgress => ({
  abandon: {
    offered: faker.datatype.boolean(),
    since: faker.date.past().toISOString().slice(0, 19) + "Z",
  },
  id: faker.string.alpha({ length: { min: 10, max: 20 } }),
  ...(faker.datatype.boolean() ? { leftSeconds: faker.number.int() } : {}),
  peer: faker.string.alpha({ length: { min: 10, max: 20 } }),
  ...(faker.datatype.boolean() ? { rate: faker.number.float({ fractionDigits: 2 }) } : {}),
  ...(faker.datatype.boolean()
    ? {
        reason: faker.helpers.arrayElement([
          "canceled",
          "stalled",
          "backup_failed",
          "receiver_refused",
          "receiver_restarted",
          "staging_failed",
          "crashed",
          "abandoned",
        ] as const),
      }
    : {}),
  self: faker.string.alpha({ length: { min: 10, max: 20 } }),
  ...(faker.datatype.boolean() ? { sent: faker.number.int() } : {}),
  side: faker.helpers.arrayElement(["sender", "receiver"] as const),
  stage: faker.helpers.arrayElement([
    "pausing",
    "freezing",
    "shipping",
    "committed",
    "stepping-down",
    "aborted",
    "abandoned",
    "receiving",
    "staged",
    "swapping",
    "swapped",
    "going",
    "swapping-back",
  ] as const),
  ...(faker.datatype.boolean() ? { total: faker.number.int() } : {}),
  until: faker.date.past().toISOString().slice(0, 19) + "Z",
  ...overrideResponse,
});

export const getStartHandoverResponseMock = (
  overrideResponse: Partial<Extract<HandoverStarted, object>> = {},
): HandoverStarted => ({
  id: faker.string.alpha({ length: { min: 10, max: 20 } }),
  ...overrideResponse,
});

export const getGetHandoverPreviewResponseMock = (
  overrideResponse: Partial<Extract<HandoverPreview, object>> = {},
): HandoverPreview => ({
  asks: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(() => ({
    kind: faker.helpers.arrayElement(["cantConnect", "straggler"] as const),
    name: faker.string.alpha({ length: { min: 10, max: 20 } }),
    nodeId: faker.string.uuid(),
  })),
  bytes: faker.number.int(),
  case: faker.helpers.arrayElement(["refused", "asks", "ready"] as const),
  details: {
    allConnect: faker.datatype.boolean(),
    homeFolderBecomesDestination: faker.datatype.boolean(),
    mediaServers: Array.from(
      { length: faker.number.int({ min: 1, max: 10 }) },
      (_, i) => i + 1,
    ).map(() => faker.string.alpha({ length: { min: 10, max: 20 } })),
    need: faker.number.int(),
    nodeLinkTransfers: Array.from(
      { length: faker.number.int({ min: 1, max: 10 }) },
      (_, i) => i + 1,
    ).map(() => ({
      a: faker.string.alpha({ length: { min: 10, max: 20 } }),
      b: faker.string.alpha({ length: { min: 10, max: 20 } }),
      count: faker.number.int(),
    })),
    pagesThroughTarget: faker.datatype.boolean(),
    postersAgain: faker.datatype.boolean(),
    relayHttpsPauses: faker.datatype.boolean(),
    targetFree: faker.number.int(),
    targetVersion: faker.string.alpha({ length: { min: 10, max: 20 } }),
  },
  estimateSeconds: faker.number.int(),
  ...(faker.datatype.boolean()
    ? {
        refusal: {
          ...(faker.datatype.boolean() ? { free: faker.number.int() } : {}),
          ...(faker.datatype.boolean() ? { need: faker.number.int() } : {}),
          reason: faker.helpers.arrayElement([
            "not_a_worker",
            "offline",
            "version",
            "restoring",
            "updating",
            "wiping",
            "changing",
            "reconciling",
            "superseded",
            "space",
            "unanswered",
          ] as const),
          ...(faker.datatype.boolean()
            ? { selfVersion: faker.string.alpha({ length: { min: 10, max: 20 } }) }
            : {}),
          ...(faker.datatype.boolean()
            ? { targetVersion: faker.string.alpha({ length: { min: 10, max: 20 } }) }
            : {}),
        },
      }
    : {}),
  self: faker.string.alpha({ length: { min: 10, max: 20 } }),
  target: faker.string.alpha({ length: { min: 10, max: 20 } }),
  tells: {
    ...(faker.datatype.boolean()
      ? { certificateFiles: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    ...(faker.datatype.boolean()
      ? {
          mail: {
            host: faker.string.alpha({ length: { min: 10, max: 20 } }),
            port: faker.number.int(),
          },
        }
      : {}),
    offline: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
      () => faker.string.alpha({ length: { min: 10, max: 20 } }),
    ),
    onlyOnTarget: faker.datatype.boolean(),
    ...(faker.datatype.boolean()
      ? { rollback: faker.string.alpha({ length: { min: 10, max: 20 } }) }
      : {}),
    timeZone: faker.datatype.boolean(),
  },
  ...overrideResponse,
});

export const getGetHandoverMockHandler = (
  overrideResponse?:
    | HandoverProgress
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<HandoverProgress> | HandoverProgress),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/handover",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getGetHandoverResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};

export const getAbandonHandoverMockHandler = (
  overrideResponse?:
    | void
    | ((info: Parameters<Parameters<typeof http.post>[1]>[0]) => Promise<void> | void),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/handover/abandon",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      if (typeof overrideResponse === "function") {
        await overrideResponse(info);
      }

      return new HttpResponse(null, { status: 202 });
    },
    options,
  );
};

export const getCancelHandoverMockHandler = (
  overrideResponse?:
    | void
    | ((info: Parameters<Parameters<typeof http.post>[1]>[0]) => Promise<void> | void),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/handover/cancel",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      if (typeof overrideResponse === "function") {
        await overrideResponse(info);
      }

      return new HttpResponse(null, { status: 202 });
    },
    options,
  );
};

export const getStartHandoverMockHandler = (
  overrideResponse?:
    | HandoverStarted
    | ((
        info: Parameters<Parameters<typeof http.post>[1]>[0],
      ) => Promise<HandoverStarted> | HandoverStarted),
  options?: RequestHandlerOptions,
) => {
  return http.post(
    "*/api/v1/nodes/:id/handover",
    async (info: Parameters<Parameters<typeof http.post>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getStartHandoverResponseMock(),
        { status: 202 },
      );
    },
    options,
  );
};

export const getGetHandoverPreviewMockHandler = (
  overrideResponse?:
    | HandoverPreview
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<HandoverPreview> | HandoverPreview),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/nodes/:id/handover/preview",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getGetHandoverPreviewResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};
export const getHandoverMock = () => [
  getGetHandoverMockHandler(),
  getAbandonHandoverMockHandler(),
  getCancelHandoverMockHandler(),
  getStartHandoverMockHandler(),
  getGetHandoverPreviewMockHandler(),
];
