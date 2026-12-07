import {
  queryOptions as queryOptionsBuilder,
  useMutation,
  useSuspenseQuery,
} from "@tanstack/react-query";
import type {
  DataTag,
  MutationFunction,
  QueryClient,
  QueryFunction,
  QueryKey,
  UseMutationOptions,
  UseMutationResult,
  UseSuspenseQueryOptions,
  UseSuspenseQueryResult,
} from "@tanstack/react-query";

import type {
  CreateIntakeRun401,
  CreateIntakeRun403,
  CreateIntakeRun409,
  CreateIntakeRun422,
  CreateIntakeRun500,
  CreateIntakeRun503,
  CreateIntakeRunInputBody,
  DiscardIntakeRun401,
  DiscardIntakeRun403,
  DiscardIntakeRun404,
  DiscardIntakeRun409,
  DiscardIntakeRun422,
  DiscardIntakeRun500,
  DiscardIntakeRun503,
  GetCurrentIntakeRun401,
  GetCurrentIntakeRun403,
  GetCurrentIntakeRun404,
  GetCurrentIntakeRun409,
  GetCurrentIntakeRun500,
  GetCurrentIntakeRun503,
  GetIntakeFound401,
  GetIntakeFound403,
  GetIntakeFound409,
  GetIntakeFound422,
  GetIntakeFound500,
  GetIntakeFound503,
  GetIntakeFoundParams,
  IntakeFoundOutputBody,
  IntakeResetLinksOutputBody,
  IntakeRowsOutputBody,
  IntakeRun,
  ListIntakeRows401,
  ListIntakeRows403,
  ListIntakeRows404,
  ListIntakeRows409,
  ListIntakeRows422,
  ListIntakeRows500,
  ListIntakeRows503,
  ListIntakeRowsParams,
  PatchIntakeRun401,
  PatchIntakeRun403,
  PatchIntakeRun404,
  PatchIntakeRun409,
  PatchIntakeRun422,
  PatchIntakeRun500,
  PatchIntakeRun503,
  PatchIntakeRunInputBody,
  SendIntakeResetLinks401,
  SendIntakeResetLinks403,
  SendIntakeResetLinks404,
  SendIntakeResetLinks409,
  SendIntakeResetLinks422,
  SendIntakeResetLinks500,
  SendIntakeResetLinks503,
  StartIntakeRun401,
  StartIntakeRun403,
  StartIntakeRun404,
  StartIntakeRun409,
  StartIntakeRun422,
  StartIntakeRun500,
  StartIntakeRun503,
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

export const getGetIntakeFoundUrl = (params: GetIntakeFoundParams) => {
  const normalizedParams = new URLSearchParams();

  Object.entries(params || {}).forEach(([key, value]) => {
    if (value !== undefined) {
      normalizedParams.append(key, value === null ? "null" : String(value));
    }
  });

  const stringifiedParams = normalizedParams.toString();

  return stringifiedParams.length > 0
    ? `/api/v1/intake/found?${stringifiedParams}`
    : `/api/v1/intake/found`;
};

/**
 * @summary Find SlipStream v1's database at its default place on each Ready Node
 */
export const getIntakeFound = async (
  params: GetIntakeFoundParams,
  options?: Parameters<typeof apiFetch>[1],
): Promise<IntakeFoundOutputBody> => {
  return apiFetch<IntakeFoundOutputBody>(getGetIntakeFoundUrl(params), {
    ...options,
    method: "GET",
  });
};

export const getGetIntakeFoundQueryKey = (params?: GetIntakeFoundParams) => {
  return [`/api/v1/intake/found`, ...(params ? [params] : [])] as const;
};

export const getGetIntakeFoundSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof getIntakeFound>>,
  TError = ErrorType<
    | GetIntakeFound401
    | GetIntakeFound403
    | GetIntakeFound409
    | GetIntakeFound422
    | GetIntakeFound500
    | GetIntakeFound503
  >,
>(
  params: GetIntakeFoundParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getIntakeFound>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getGetIntakeFoundQueryKey(params);

  const queryFn: QueryFunction<Awaited<ReturnType<typeof getIntakeFound>>> = ({ signal }) =>
    getIntakeFound(params, { signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof getIntakeFound>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type GetIntakeFoundSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof getIntakeFound>>
>;
export type GetIntakeFoundSuspenseQueryError = ErrorType<
  | GetIntakeFound401
  | GetIntakeFound403
  | GetIntakeFound409
  | GetIntakeFound422
  | GetIntakeFound500
  | GetIntakeFound503
>;

export function useGetIntakeFoundSuspense<
  TData = Awaited<ReturnType<typeof getIntakeFound>>,
  TError = ErrorType<
    | GetIntakeFound401
    | GetIntakeFound403
    | GetIntakeFound409
    | GetIntakeFound422
    | GetIntakeFound500
    | GetIntakeFound503
  >,
>(
  params: GetIntakeFoundParams,
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getIntakeFound>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetIntakeFoundSuspense<
  TData = Awaited<ReturnType<typeof getIntakeFound>>,
  TError = ErrorType<
    | GetIntakeFound401
    | GetIntakeFound403
    | GetIntakeFound409
    | GetIntakeFound422
    | GetIntakeFound500
    | GetIntakeFound503
  >,
>(
  params: GetIntakeFoundParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getIntakeFound>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetIntakeFoundSuspense<
  TData = Awaited<ReturnType<typeof getIntakeFound>>,
  TError = ErrorType<
    | GetIntakeFound401
    | GetIntakeFound403
    | GetIntakeFound409
    | GetIntakeFound422
    | GetIntakeFound500
    | GetIntakeFound503
  >,
>(
  params: GetIntakeFoundParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getIntakeFound>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary Find SlipStream v1's database at its default place on each Ready Node
 */

export function useGetIntakeFoundSuspense<
  TData = Awaited<ReturnType<typeof getIntakeFound>>,
  TError = ErrorType<
    | GetIntakeFound401
    | GetIntakeFound403
    | GetIntakeFound409
    | GetIntakeFound422
    | GetIntakeFound500
    | GetIntakeFound503
  >,
>(
  params: GetIntakeFoundParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getIntakeFound>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getGetIntakeFoundSuspenseQueryOptions(params, options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getCreateIntakeRunUrl = () => {
  return `/api/v1/intake/runs`;
};

/**
 * @summary Read a database file on a Node, replacing a run that hasn't started bringing in
 */
export const createIntakeRun = async (
  createIntakeRunInputBody: CreateIntakeRunInputBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<IntakeRun> => {
  const getHeaders = (
    h?: NonNullable<RequestInit["headers"]>,
  ): Record<string, string | readonly string[]> => {
    if (!h) return {};
    if (h instanceof Headers) return Object.fromEntries(h.entries());
    if (Symbol.iterator in h) {
      return Object.fromEntries(
        Array.from(
          h as Iterable<Iterable<string>>,
          (entry) => Array.from(entry) as [string, string],
        ),
      );
    }
    const headers: Record<string, string | readonly string[]> = {};
    for (const [name, value] of Object.entries<string | readonly string[] | undefined>(h)) {
      if (value !== undefined) headers[name] = value;
    }
    return headers;
  };
  return apiFetch<IntakeRun>(getCreateIntakeRunUrl(), {
    ...options,
    method: "POST",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(createIntakeRunInputBody),
  });
};

export const getCreateIntakeRunMutationKey = () => ["createIntakeRun"] as const;

export const getCreateIntakeRunMutationOptions = <
  TError = ErrorType<
    | CreateIntakeRun401
    | CreateIntakeRun403
    | CreateIntakeRun409
    | CreateIntakeRun422
    | CreateIntakeRun500
    | CreateIntakeRun503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof createIntakeRun>>,
    TError,
    CreateIntakeRunMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof createIntakeRun>>,
  TError,
  CreateIntakeRunMutationVariables,
  TContext
> => {
  const mutationKey = getCreateIntakeRunMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof createIntakeRun>>,
    CreateIntakeRunMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return createIntakeRun(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type CreateIntakeRunMutationResult = NonNullable<
  Awaited<ReturnType<typeof createIntakeRun>>
>;
export type CreateIntakeRunMutationBody = CreateIntakeRunInputBody;
export type CreateIntakeRunMutationError = ErrorType<
  | CreateIntakeRun401
  | CreateIntakeRun403
  | CreateIntakeRun409
  | CreateIntakeRun422
  | CreateIntakeRun500
  | CreateIntakeRun503
>;
export type CreateIntakeRunMutationVariables = { data: CreateIntakeRunInputBody };

/**
 * @summary Read a database file on a Node, replacing a run that hasn't started bringing in
 */
export const useCreateIntakeRun = <
  TError = ErrorType<
    | CreateIntakeRun401
    | CreateIntakeRun403
    | CreateIntakeRun409
    | CreateIntakeRun422
    | CreateIntakeRun500
    | CreateIntakeRun503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof createIntakeRun>>,
      TError,
      CreateIntakeRunMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof createIntakeRun>>,
  TError,
  CreateIntakeRunMutationVariables,
  TContext
> => {
  return useMutation(getCreateIntakeRunMutationOptions(options), queryClient);
};
export const getGetCurrentIntakeRunUrl = () => {
  return `/api/v1/intake/runs/current`;
};

/**
 * @summary Get the open Intake run, or the one brought in, with its preview
 */
export const getCurrentIntakeRun = async (
  options?: Parameters<typeof apiFetch>[1],
): Promise<IntakeRun> => {
  return apiFetch<IntakeRun>(getGetCurrentIntakeRunUrl(), {
    ...options,
    method: "GET",
  });
};

export const getGetCurrentIntakeRunQueryKey = () => {
  return [`/api/v1/intake/runs/current`] as const;
};

export const getGetCurrentIntakeRunSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof getCurrentIntakeRun>>,
  TError = ErrorType<
    | GetCurrentIntakeRun401
    | GetCurrentIntakeRun403
    | GetCurrentIntakeRun404
    | GetCurrentIntakeRun409
    | GetCurrentIntakeRun500
    | GetCurrentIntakeRun503
  >,
>(options?: {
  query?: Partial<
    UseSuspenseQueryOptions<Awaited<ReturnType<typeof getCurrentIntakeRun>>, TError, TData>
  >;
  request?: SecondParameter<typeof apiFetch>;
}) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getGetCurrentIntakeRunQueryKey();

  const queryFn: QueryFunction<Awaited<ReturnType<typeof getCurrentIntakeRun>>> = ({ signal }) =>
    getCurrentIntakeRun({ signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof getCurrentIntakeRun>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type GetCurrentIntakeRunSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof getCurrentIntakeRun>>
>;
export type GetCurrentIntakeRunSuspenseQueryError = ErrorType<
  | GetCurrentIntakeRun401
  | GetCurrentIntakeRun403
  | GetCurrentIntakeRun404
  | GetCurrentIntakeRun409
  | GetCurrentIntakeRun500
  | GetCurrentIntakeRun503
>;

export function useGetCurrentIntakeRunSuspense<
  TData = Awaited<ReturnType<typeof getCurrentIntakeRun>>,
  TError = ErrorType<
    | GetCurrentIntakeRun401
    | GetCurrentIntakeRun403
    | GetCurrentIntakeRun404
    | GetCurrentIntakeRun409
    | GetCurrentIntakeRun500
    | GetCurrentIntakeRun503
  >,
>(
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getCurrentIntakeRun>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetCurrentIntakeRunSuspense<
  TData = Awaited<ReturnType<typeof getCurrentIntakeRun>>,
  TError = ErrorType<
    | GetCurrentIntakeRun401
    | GetCurrentIntakeRun403
    | GetCurrentIntakeRun404
    | GetCurrentIntakeRun409
    | GetCurrentIntakeRun500
    | GetCurrentIntakeRun503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getCurrentIntakeRun>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetCurrentIntakeRunSuspense<
  TData = Awaited<ReturnType<typeof getCurrentIntakeRun>>,
  TError = ErrorType<
    | GetCurrentIntakeRun401
    | GetCurrentIntakeRun403
    | GetCurrentIntakeRun404
    | GetCurrentIntakeRun409
    | GetCurrentIntakeRun500
    | GetCurrentIntakeRun503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getCurrentIntakeRun>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary Get the open Intake run, or the one brought in, with its preview
 */

export function useGetCurrentIntakeRunSuspense<
  TData = Awaited<ReturnType<typeof getCurrentIntakeRun>>,
  TError = ErrorType<
    | GetCurrentIntakeRun401
    | GetCurrentIntakeRun403
    | GetCurrentIntakeRun404
    | GetCurrentIntakeRun409
    | GetCurrentIntakeRun500
    | GetCurrentIntakeRun503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getCurrentIntakeRun>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getGetCurrentIntakeRunSuspenseQueryOptions(options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getDiscardIntakeRunUrl = (id: string) => {
  return `/api/v1/intake/runs/${id}`;
};

/**
 * @summary Discard a run that hasn't started bringing in, and its snapshot
 */
export const discardIntakeRun = async (
  id: string,
  options?: Parameters<typeof apiFetch>[1],
): Promise<void> => {
  return apiFetch<void>(getDiscardIntakeRunUrl(id), {
    ...options,
    method: "DELETE",
  });
};

export const getDiscardIntakeRunMutationKey = () => ["discardIntakeRun"] as const;

export const getDiscardIntakeRunMutationOptions = <
  TError = ErrorType<
    | DiscardIntakeRun401
    | DiscardIntakeRun403
    | DiscardIntakeRun404
    | DiscardIntakeRun409
    | DiscardIntakeRun422
    | DiscardIntakeRun500
    | DiscardIntakeRun503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof discardIntakeRun>>,
    TError,
    DiscardIntakeRunMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof discardIntakeRun>>,
  TError,
  DiscardIntakeRunMutationVariables,
  TContext
> => {
  const mutationKey = getDiscardIntakeRunMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof discardIntakeRun>>,
    DiscardIntakeRunMutationVariables
  > = (props) => {
    const { id } = props ?? {};

    return discardIntakeRun(id, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type DiscardIntakeRunMutationResult = NonNullable<
  Awaited<ReturnType<typeof discardIntakeRun>>
>;

export type DiscardIntakeRunMutationError = ErrorType<
  | DiscardIntakeRun401
  | DiscardIntakeRun403
  | DiscardIntakeRun404
  | DiscardIntakeRun409
  | DiscardIntakeRun422
  | DiscardIntakeRun500
  | DiscardIntakeRun503
>;
export type DiscardIntakeRunMutationVariables = { id: string };

/**
 * @summary Discard a run that hasn't started bringing in, and its snapshot
 */
export const useDiscardIntakeRun = <
  TError = ErrorType<
    | DiscardIntakeRun401
    | DiscardIntakeRun403
    | DiscardIntakeRun404
    | DiscardIntakeRun409
    | DiscardIntakeRun422
    | DiscardIntakeRun500
    | DiscardIntakeRun503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof discardIntakeRun>>,
      TError,
      DiscardIntakeRunMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof discardIntakeRun>>,
  TError,
  DiscardIntakeRunMutationVariables,
  TContext
> => {
  return useMutation(getDiscardIntakeRunMutationOptions(options), queryClient);
};
export const getPatchIntakeRunUrl = (id: string) => {
  return `/api/v1/intake/runs/${id}`;
};

/**
 * @summary Change a ready run's mappings and which rows come over
 */
export const patchIntakeRun = async (
  id: string,
  patchIntakeRunInputBody: PatchIntakeRunInputBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<IntakeRun> => {
  const getHeaders = (
    h?: NonNullable<RequestInit["headers"]>,
  ): Record<string, string | readonly string[]> => {
    if (!h) return {};
    if (h instanceof Headers) return Object.fromEntries(h.entries());
    if (Symbol.iterator in h) {
      return Object.fromEntries(
        Array.from(
          h as Iterable<Iterable<string>>,
          (entry) => Array.from(entry) as [string, string],
        ),
      );
    }
    const headers: Record<string, string | readonly string[]> = {};
    for (const [name, value] of Object.entries<string | readonly string[] | undefined>(h)) {
      if (value !== undefined) headers[name] = value;
    }
    return headers;
  };
  return apiFetch<IntakeRun>(getPatchIntakeRunUrl(id), {
    ...options,
    method: "PATCH",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(patchIntakeRunInputBody),
  });
};

export const getPatchIntakeRunMutationKey = () => ["patchIntakeRun"] as const;

export const getPatchIntakeRunMutationOptions = <
  TError = ErrorType<
    | PatchIntakeRun401
    | PatchIntakeRun403
    | PatchIntakeRun404
    | PatchIntakeRun409
    | PatchIntakeRun422
    | PatchIntakeRun500
    | PatchIntakeRun503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof patchIntakeRun>>,
    TError,
    PatchIntakeRunMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof patchIntakeRun>>,
  TError,
  PatchIntakeRunMutationVariables,
  TContext
> => {
  const mutationKey = getPatchIntakeRunMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof patchIntakeRun>>,
    PatchIntakeRunMutationVariables
  > = (props) => {
    const { id, data } = props ?? {};

    return patchIntakeRun(id, data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type PatchIntakeRunMutationResult = NonNullable<Awaited<ReturnType<typeof patchIntakeRun>>>;
export type PatchIntakeRunMutationBody = PatchIntakeRunInputBody;
export type PatchIntakeRunMutationError = ErrorType<
  | PatchIntakeRun401
  | PatchIntakeRun403
  | PatchIntakeRun404
  | PatchIntakeRun409
  | PatchIntakeRun422
  | PatchIntakeRun500
  | PatchIntakeRun503
>;
export type PatchIntakeRunMutationVariables = { id: string; data: PatchIntakeRunInputBody };

/**
 * @summary Change a ready run's mappings and which rows come over
 */
export const usePatchIntakeRun = <
  TError = ErrorType<
    | PatchIntakeRun401
    | PatchIntakeRun403
    | PatchIntakeRun404
    | PatchIntakeRun409
    | PatchIntakeRun422
    | PatchIntakeRun500
    | PatchIntakeRun503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof patchIntakeRun>>,
      TError,
      PatchIntakeRunMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof patchIntakeRun>>,
  TError,
  PatchIntakeRunMutationVariables,
  TContext
> => {
  return useMutation(getPatchIntakeRunMutationOptions(options), queryClient);
};
export const getSendIntakeResetLinksUrl = (id: string) => {
  return `/api/v1/intake/runs/${id}/reset-links`;
};

/**
 * @summary Issue a Reset link to each person the run brought in who wasn't sent one, and email them in the background
 */
export const sendIntakeResetLinks = async (
  id: string,
  options?: Parameters<typeof apiFetch>[1],
): Promise<IntakeResetLinksOutputBody> => {
  return apiFetch<IntakeResetLinksOutputBody>(getSendIntakeResetLinksUrl(id), {
    ...options,
    method: "POST",
  });
};

export const getSendIntakeResetLinksMutationKey = () => ["sendIntakeResetLinks"] as const;

export const getSendIntakeResetLinksMutationOptions = <
  TError = ErrorType<
    | SendIntakeResetLinks401
    | SendIntakeResetLinks403
    | SendIntakeResetLinks404
    | SendIntakeResetLinks409
    | SendIntakeResetLinks422
    | SendIntakeResetLinks500
    | SendIntakeResetLinks503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof sendIntakeResetLinks>>,
    TError,
    SendIntakeResetLinksMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof sendIntakeResetLinks>>,
  TError,
  SendIntakeResetLinksMutationVariables,
  TContext
> => {
  const mutationKey = getSendIntakeResetLinksMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof sendIntakeResetLinks>>,
    SendIntakeResetLinksMutationVariables
  > = (props) => {
    const { id } = props ?? {};

    return sendIntakeResetLinks(id, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type SendIntakeResetLinksMutationResult = NonNullable<
  Awaited<ReturnType<typeof sendIntakeResetLinks>>
>;

export type SendIntakeResetLinksMutationError = ErrorType<
  | SendIntakeResetLinks401
  | SendIntakeResetLinks403
  | SendIntakeResetLinks404
  | SendIntakeResetLinks409
  | SendIntakeResetLinks422
  | SendIntakeResetLinks500
  | SendIntakeResetLinks503
>;
export type SendIntakeResetLinksMutationVariables = { id: string };

/**
 * @summary Issue a Reset link to each person the run brought in who wasn't sent one, and email them in the background
 */
export const useSendIntakeResetLinks = <
  TError = ErrorType<
    | SendIntakeResetLinks401
    | SendIntakeResetLinks403
    | SendIntakeResetLinks404
    | SendIntakeResetLinks409
    | SendIntakeResetLinks422
    | SendIntakeResetLinks500
    | SendIntakeResetLinks503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof sendIntakeResetLinks>>,
      TError,
      SendIntakeResetLinksMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof sendIntakeResetLinks>>,
  TError,
  SendIntakeResetLinksMutationVariables,
  TContext
> => {
  return useMutation(getSendIntakeResetLinksMutationOptions(options), queryClient);
};
export const getListIntakeRowsUrl = (id: string, params?: ListIntakeRowsParams) => {
  const normalizedParams = new URLSearchParams();

  Object.entries(params || {}).forEach(([key, value]) => {
    if (value !== undefined) {
      normalizedParams.append(key, value === null ? "null" : String(value));
    }
  });

  const stringifiedParams = normalizedParams.toString();

  return stringifiedParams.length > 0
    ? `/api/v1/intake/runs/${id}/rows?${stringifiedParams}`
    : `/api/v1/intake/runs/${id}/rows`;
};

/**
 * @summary List a run's rows in pages
 */
export const listIntakeRows = async (
  id: string,
  params?: ListIntakeRowsParams,
  options?: Parameters<typeof apiFetch>[1],
): Promise<IntakeRowsOutputBody> => {
  return apiFetch<IntakeRowsOutputBody>(getListIntakeRowsUrl(id, params), {
    ...options,
    method: "GET",
  });
};

export const getListIntakeRowsQueryKey = (id: string, params?: ListIntakeRowsParams) => {
  return [`/api/v1/intake/runs/${id}/rows`, ...(params ? [params] : [])] as const;
};

export const getListIntakeRowsSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof listIntakeRows>>,
  TError = ErrorType<
    | ListIntakeRows401
    | ListIntakeRows403
    | ListIntakeRows404
    | ListIntakeRows409
    | ListIntakeRows422
    | ListIntakeRows500
    | ListIntakeRows503
  >,
>(
  id: string,
  params?: ListIntakeRowsParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listIntakeRows>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getListIntakeRowsQueryKey(id, params);

  const queryFn: QueryFunction<Awaited<ReturnType<typeof listIntakeRows>>> = ({ signal }) =>
    listIntakeRows(id, params, { signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof listIntakeRows>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type ListIntakeRowsSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof listIntakeRows>>
>;
export type ListIntakeRowsSuspenseQueryError = ErrorType<
  | ListIntakeRows401
  | ListIntakeRows403
  | ListIntakeRows404
  | ListIntakeRows409
  | ListIntakeRows422
  | ListIntakeRows500
  | ListIntakeRows503
>;

export function useListIntakeRowsSuspense<
  TData = Awaited<ReturnType<typeof listIntakeRows>>,
  TError = ErrorType<
    | ListIntakeRows401
    | ListIntakeRows403
    | ListIntakeRows404
    | ListIntakeRows409
    | ListIntakeRows422
    | ListIntakeRows500
    | ListIntakeRows503
  >,
>(
  id: string,
  params: undefined | ListIntakeRowsParams,
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listIntakeRows>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListIntakeRowsSuspense<
  TData = Awaited<ReturnType<typeof listIntakeRows>>,
  TError = ErrorType<
    | ListIntakeRows401
    | ListIntakeRows403
    | ListIntakeRows404
    | ListIntakeRows409
    | ListIntakeRows422
    | ListIntakeRows500
    | ListIntakeRows503
  >,
>(
  id: string,
  params?: ListIntakeRowsParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listIntakeRows>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListIntakeRowsSuspense<
  TData = Awaited<ReturnType<typeof listIntakeRows>>,
  TError = ErrorType<
    | ListIntakeRows401
    | ListIntakeRows403
    | ListIntakeRows404
    | ListIntakeRows409
    | ListIntakeRows422
    | ListIntakeRows500
    | ListIntakeRows503
  >,
>(
  id: string,
  params?: ListIntakeRowsParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listIntakeRows>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary List a run's rows in pages
 */

export function useListIntakeRowsSuspense<
  TData = Awaited<ReturnType<typeof listIntakeRows>>,
  TError = ErrorType<
    | ListIntakeRows401
    | ListIntakeRows403
    | ListIntakeRows404
    | ListIntakeRows409
    | ListIntakeRows422
    | ListIntakeRows500
    | ListIntakeRows503
  >,
>(
  id: string,
  params?: ListIntakeRowsParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listIntakeRows>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getListIntakeRowsSuspenseQueryOptions(id, params, options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getStartIntakeRunUrl = (id: string) => {
  return `/api/v1/intake/runs/${id}/start`;
};

/**
 * @summary Start bringing in a ready run; a run already bringing in changes nothing
 */
export const startIntakeRun = async (
  id: string,
  options?: Parameters<typeof apiFetch>[1],
): Promise<IntakeRun> => {
  return apiFetch<IntakeRun>(getStartIntakeRunUrl(id), {
    ...options,
    method: "POST",
  });
};

export const getStartIntakeRunMutationKey = () => ["startIntakeRun"] as const;

export const getStartIntakeRunMutationOptions = <
  TError = ErrorType<
    | StartIntakeRun401
    | StartIntakeRun403
    | StartIntakeRun404
    | StartIntakeRun409
    | StartIntakeRun422
    | StartIntakeRun500
    | StartIntakeRun503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof startIntakeRun>>,
    TError,
    StartIntakeRunMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof startIntakeRun>>,
  TError,
  StartIntakeRunMutationVariables,
  TContext
> => {
  const mutationKey = getStartIntakeRunMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof startIntakeRun>>,
    StartIntakeRunMutationVariables
  > = (props) => {
    const { id } = props ?? {};

    return startIntakeRun(id, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type StartIntakeRunMutationResult = NonNullable<Awaited<ReturnType<typeof startIntakeRun>>>;

export type StartIntakeRunMutationError = ErrorType<
  | StartIntakeRun401
  | StartIntakeRun403
  | StartIntakeRun404
  | StartIntakeRun409
  | StartIntakeRun422
  | StartIntakeRun500
  | StartIntakeRun503
>;
export type StartIntakeRunMutationVariables = { id: string };

/**
 * @summary Start bringing in a ready run; a run already bringing in changes nothing
 */
export const useStartIntakeRun = <
  TError = ErrorType<
    | StartIntakeRun401
    | StartIntakeRun403
    | StartIntakeRun404
    | StartIntakeRun409
    | StartIntakeRun422
    | StartIntakeRun500
    | StartIntakeRun503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof startIntakeRun>>,
      TError,
      StartIntakeRunMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof startIntakeRun>>,
  TError,
  StartIntakeRunMutationVariables,
  TContext
> => {
  return useMutation(getStartIntakeRunMutationOptions(options), queryClient);
};
