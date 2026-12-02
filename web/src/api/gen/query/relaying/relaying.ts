import { queryOptions as queryOptionsBuilder, useSuspenseQuery } from "@tanstack/react-query";
import type {
  DataTag,
  QueryClient,
  QueryFunction,
  QueryKey,
  UseSuspenseQueryOptions,
  UseSuspenseQueryResult,
} from "@tanstack/react-query";

import type {
  GetNodeRelay401,
  GetNodeRelay403,
  GetNodeRelay404,
  GetNodeRelay409,
  GetNodeRelay422,
  GetNodeRelay500,
  GetNodeRelay501,
  RelayingRelay,
} from "../../model";

import { apiFetch } from "../../../fetch.ts";
import type { ErrorType } from "../../../fetch.ts";

type SecondParameter<T extends (...args: never) => unknown> = Parameters<T>[1];

const withQueryKey = <T extends object, K>(query: T, queryKey: K): T & { queryKey: K } => {
  const result = { queryKey } as T & { queryKey: K };
  for (const key of Object.keys(query)) {
    // The explicit queryKey always wins, matching the previous
    // `{ ...query, queryKey }` spread where it was set last.
    if (key === "queryKey") continue;
    Object.defineProperty(result, key, {
      enumerable: true,
      configurable: true,
      get: () => (query as Record<string, unknown>)[key],
    });
  }
  return result;
};

export const getGetNodeRelayUrl = (id: string) => {
  return `/api/v1/nodes/${id}/relay`;
};

/**
 * @summary Get a Relay Node's Relay section: what it forwards, its traffic, its listeners and a pending move
 */
export const getNodeRelay = async (
  id: string,
  options?: Parameters<typeof apiFetch>[1],
): Promise<RelayingRelay> => {
  return apiFetch<RelayingRelay>(getGetNodeRelayUrl(id), {
    ...options,
    method: "GET",
  });
};

export const getGetNodeRelayQueryKey = (id: string) => {
  return [`/api/v1/nodes/${id}/relay`] as const;
};

export const getGetNodeRelaySuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof getNodeRelay>>,
  TError = ErrorType<
    | GetNodeRelay401
    | GetNodeRelay403
    | GetNodeRelay404
    | GetNodeRelay409
    | GetNodeRelay422
    | GetNodeRelay500
    | GetNodeRelay501
  >,
>(
  id: string,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getNodeRelay>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getGetNodeRelayQueryKey(id);

  const queryFn: QueryFunction<Awaited<ReturnType<typeof getNodeRelay>>> = ({ signal }) =>
    getNodeRelay(id, { signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof getNodeRelay>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type GetNodeRelaySuspenseQueryResult = NonNullable<Awaited<ReturnType<typeof getNodeRelay>>>;
export type GetNodeRelaySuspenseQueryError = ErrorType<
  | GetNodeRelay401
  | GetNodeRelay403
  | GetNodeRelay404
  | GetNodeRelay409
  | GetNodeRelay422
  | GetNodeRelay500
  | GetNodeRelay501
>;

export function useGetNodeRelaySuspense<
  TData = Awaited<ReturnType<typeof getNodeRelay>>,
  TError = ErrorType<
    | GetNodeRelay401
    | GetNodeRelay403
    | GetNodeRelay404
    | GetNodeRelay409
    | GetNodeRelay422
    | GetNodeRelay500
    | GetNodeRelay501
  >,
>(
  id: string,
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getNodeRelay>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetNodeRelaySuspense<
  TData = Awaited<ReturnType<typeof getNodeRelay>>,
  TError = ErrorType<
    | GetNodeRelay401
    | GetNodeRelay403
    | GetNodeRelay404
    | GetNodeRelay409
    | GetNodeRelay422
    | GetNodeRelay500
    | GetNodeRelay501
  >,
>(
  id: string,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getNodeRelay>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetNodeRelaySuspense<
  TData = Awaited<ReturnType<typeof getNodeRelay>>,
  TError = ErrorType<
    | GetNodeRelay401
    | GetNodeRelay403
    | GetNodeRelay404
    | GetNodeRelay409
    | GetNodeRelay422
    | GetNodeRelay500
    | GetNodeRelay501
  >,
>(
  id: string,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getNodeRelay>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary Get a Relay Node's Relay section: what it forwards, its traffic, its listeners and a pending move
 */

export function useGetNodeRelaySuspense<
  TData = Awaited<ReturnType<typeof getNodeRelay>>,
  TError = ErrorType<
    | GetNodeRelay401
    | GetNodeRelay403
    | GetNodeRelay404
    | GetNodeRelay409
    | GetNodeRelay422
    | GetNodeRelay500
    | GetNodeRelay501
  >,
>(
  id: string,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getNodeRelay>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getGetNodeRelaySuspenseQueryOptions(id, options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}
