import { faker } from "@faker-js/faker";

import { HttpResponse, http } from "msw";
import type { RequestHandlerOptions } from "msw";

import type { RelayingRelay } from "../../model";

export const getGetNodeRelayResponseMock = (
  overrideResponse: Partial<Extract<RelayingRelay, object>> = {},
): RelayingRelay => ({
  forwards: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      exposure: faker.string.uuid(),
      inBps: faker.number.int(),
      label: faker.string.alpha({ length: { min: 10, max: 20 } }),
      open: faker.number.int(),
      outBps: faker.number.int(),
      publicPort: faker.number.int(),
      target: faker.string.uuid(),
      transport: faker.helpers.arrayElement(["tcp", "udp"] as const),
    }),
  ),
  last30: { in: faker.number.int(), out: faker.number.int() },
  listeners: Array.from({ length: faker.number.int({ min: 1, max: 10 }) }, (_, i) => i + 1).map(
    () => ({
      bound: faker.datatype.boolean(),
      family: faker.helpers.arrayElement(["ipv4", "ipv6"] as const),
      ...(faker.datatype.boolean()
        ? { problem: faker.string.alpha({ length: { min: 10, max: 20 } }) }
        : {}),
      publicPort: faker.number.int(),
      transport: faker.helpers.arrayElement(["tcp", "udp"] as const),
    }),
  ),
  month: { in: faker.number.int(), out: faker.number.int() },
  ...(faker.datatype.boolean()
    ? {
        move: {
          from: faker.string.uuid(),
          since: faker.date.past().toISOString().slice(0, 19) + "Z",
          ...(faker.datatype.boolean() ? { to: faker.string.uuid() } : {}),
          waitingOn: faker.helpers.arrayElements(["dns", "plex"] as const),
        },
      }
    : {}),
  ...overrideResponse,
});

export const getGetNodeRelayMockHandler = (
  overrideResponse?:
    | RelayingRelay
    | ((
        info: Parameters<Parameters<typeof http.get>[1]>[0],
      ) => Promise<RelayingRelay> | RelayingRelay),
  options?: RequestHandlerOptions,
) => {
  return http.get(
    "*/api/v1/nodes/:id/relay",
    async (info: Parameters<Parameters<typeof http.get>[1]>[0]) => {
      return HttpResponse.json(
        overrideResponse !== undefined
          ? typeof overrideResponse === "function"
            ? await overrideResponse(info)
            : overrideResponse
          : getGetNodeRelayResponseMock(),
        { status: 200 },
      );
    },
    options,
  );
};
export const getRelayingMock = () => [getGetNodeRelayMockHandler()];
