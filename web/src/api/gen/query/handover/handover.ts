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
  AbandonHandover401,
  AbandonHandover403,
  AbandonHandover404,
  AbandonHandover409,
  AbandonHandover422,
  AbandonHandover500,
  AbandonInputBody,
  CancelHandover401,
  CancelHandover403,
  CancelHandover404,
  CancelHandover409,
  CancelHandover500,
  GetHandover401,
  GetHandover403,
  GetHandover404,
  GetHandover409,
  GetHandover500,
  GetHandoverPreview401,
  GetHandoverPreview403,
  GetHandoverPreview404,
  GetHandoverPreview409,
  GetHandoverPreview422,
  GetHandoverPreview500,
  GetHandoverPreview503,
  HandoverPreview,
  HandoverProgress,
  HandoverStarted,
  StartHandover401,
  StartHandover403,
  StartHandover404,
  StartHandover409,
  StartHandover422,
  StartHandover500,
  StartHandover503,
  StartInputBody,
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

export const getGetHandoverUrl = () => {
  return `/api/v1/handover`;
};

/**
 * @summary Get the progress of the Controller change running on this Node. A Member gets its stage and when the pause should end
 */
export const getHandover = async (
  options?: Parameters<typeof apiFetch>[1],
): Promise<HandoverProgress> => {
  return apiFetch<HandoverProgress>(getGetHandoverUrl(), {
    ...options,
    method: "GET",
  });
};

export const getGetHandoverQueryKey = () => {
  return [`/api/v1/handover`] as const;
};

export const getGetHandoverSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof getHandover>>,
  TError = ErrorType<
    GetHandover401 | GetHandover403 | GetHandover404 | GetHandover409 | GetHandover500
  >,
>(options?: {
  query?: Partial<UseSuspenseQueryOptions<Awaited<ReturnType<typeof getHandover>>, TError, TData>>;
  request?: SecondParameter<typeof apiFetch>;
}) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getGetHandoverQueryKey();

  const queryFn: QueryFunction<Awaited<ReturnType<typeof getHandover>>> = ({ signal }) =>
    getHandover({ signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof getHandover>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type GetHandoverSuspenseQueryResult = NonNullable<Awaited<ReturnType<typeof getHandover>>>;
export type GetHandoverSuspenseQueryError = ErrorType<
  GetHandover401 | GetHandover403 | GetHandover404 | GetHandover409 | GetHandover500
>;

export function useGetHandoverSuspense<
  TData = Awaited<ReturnType<typeof getHandover>>,
  TError = ErrorType<
    GetHandover401 | GetHandover403 | GetHandover404 | GetHandover409 | GetHandover500
  >,
>(
  options: {
    query: Partial<UseSuspenseQueryOptions<Awaited<ReturnType<typeof getHandover>>, TError, TData>>;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetHandoverSuspense<
  TData = Awaited<ReturnType<typeof getHandover>>,
  TError = ErrorType<
    GetHandover401 | GetHandover403 | GetHandover404 | GetHandover409 | GetHandover500
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getHandover>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetHandoverSuspense<
  TData = Awaited<ReturnType<typeof getHandover>>,
  TError = ErrorType<
    GetHandover401 | GetHandover403 | GetHandover404 | GetHandover409 | GetHandover500
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getHandover>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary Get the progress of the Controller change running on this Node. A Member gets its stage and when the pause should end
 */

export function useGetHandoverSuspense<
  TData = Awaited<ReturnType<typeof getHandover>>,
  TError = ErrorType<
    GetHandover401 | GetHandover403 | GetHandover404 | GetHandover409 | GetHandover500
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getHandover>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getGetHandoverSuspenseQueryOptions(options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getAbandonHandoverUrl = () => {
  return `/api/v1/handover/abandon`;
};

/**
 * @summary Finish the Controller change without the other machine, once it has been out of reach for the whole wait. This machine restarts as the Controller
 */
export const abandonHandover = async (
  abandonInputBody: AbandonInputBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<void> => {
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
  return apiFetch<void>(getAbandonHandoverUrl(), {
    ...options,
    method: "POST",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(abandonInputBody),
  });
};

export const getAbandonHandoverMutationKey = () => ["abandonHandover"] as const;

export const getAbandonHandoverMutationOptions = <
  TError = ErrorType<
    | AbandonHandover401
    | AbandonHandover403
    | AbandonHandover404
    | AbandonHandover409
    | AbandonHandover422
    | AbandonHandover500
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof abandonHandover>>,
    TError,
    AbandonHandoverMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof abandonHandover>>,
  TError,
  AbandonHandoverMutationVariables,
  TContext
> => {
  const mutationKey = getAbandonHandoverMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof abandonHandover>>,
    AbandonHandoverMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return abandonHandover(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type AbandonHandoverMutationResult = NonNullable<
  Awaited<ReturnType<typeof abandonHandover>>
>;
export type AbandonHandoverMutationBody = AbandonInputBody;
export type AbandonHandoverMutationError = ErrorType<
  | AbandonHandover401
  | AbandonHandover403
  | AbandonHandover404
  | AbandonHandover409
  | AbandonHandover422
  | AbandonHandover500
>;
export type AbandonHandoverMutationVariables = { data: AbandonInputBody };

/**
 * @summary Finish the Controller change without the other machine, once it has been out of reach for the whole wait. This machine restarts as the Controller
 */
export const useAbandonHandover = <
  TError = ErrorType<
    | AbandonHandover401
    | AbandonHandover403
    | AbandonHandover404
    | AbandonHandover409
    | AbandonHandover422
    | AbandonHandover500
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof abandonHandover>>,
      TError,
      AbandonHandoverMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof abandonHandover>>,
  TError,
  AbandonHandoverMutationVariables,
  TContext
> => {
  return useMutation(getAbandonHandoverMutationOptions(options), queryClient);
};
export const getCancelHandoverUrl = () => {
  return `/api/v1/handover/cancel`;
};

/**
 * @summary Cancel the Controller change before it commits. The Controller restarts as it was
 */
export const cancelHandover = async (options?: Parameters<typeof apiFetch>[1]): Promise<void> => {
  return apiFetch<void>(getCancelHandoverUrl(), {
    ...options,
    method: "POST",
  });
};

export const getCancelHandoverMutationKey = () => ["cancelHandover"] as const;

export const getCancelHandoverMutationOptions = <
  TError = ErrorType<
    | CancelHandover401
    | CancelHandover403
    | CancelHandover404
    | CancelHandover409
    | CancelHandover500
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<Awaited<ReturnType<typeof cancelHandover>>, TError, void, TContext>;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<Awaited<ReturnType<typeof cancelHandover>>, TError, void, TContext> => {
  const mutationKey = getCancelHandoverMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<Awaited<ReturnType<typeof cancelHandover>>, void> = () => {
    return cancelHandover(requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type CancelHandoverMutationResult = NonNullable<Awaited<ReturnType<typeof cancelHandover>>>;

export type CancelHandoverMutationError = ErrorType<
  CancelHandover401 | CancelHandover403 | CancelHandover404 | CancelHandover409 | CancelHandover500
>;

/**
 * @summary Cancel the Controller change before it commits. The Controller restarts as it was
 */
export const useCancelHandover = <
  TError = ErrorType<
    | CancelHandover401
    | CancelHandover403
    | CancelHandover404
    | CancelHandover409
    | CancelHandover500
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof cancelHandover>>,
      TError,
      void,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<Awaited<ReturnType<typeof cancelHandover>>, TError, void, TContext> => {
  return useMutation(getCancelHandoverMutationOptions(options), queryClient);
};
export const getStartHandoverUrl = (id: string) => {
  return `/api/v1/nodes/${id}/handover`;
};

/**
 * @summary Make a Worker the Controller. The Controller pauses and restarts to copy the library to it
 */
export const startHandover = async (
  id: string,
  startInputBody: StartInputBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<HandoverStarted> => {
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
  return apiFetch<HandoverStarted>(getStartHandoverUrl(id), {
    ...options,
    method: "POST",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(startInputBody),
  });
};

export const getStartHandoverMutationKey = () => ["startHandover"] as const;

export const getStartHandoverMutationOptions = <
  TError = ErrorType<
    | StartHandover401
    | StartHandover403
    | StartHandover404
    | StartHandover409
    | StartHandover422
    | StartHandover500
    | StartHandover503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof startHandover>>,
    TError,
    StartHandoverMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof startHandover>>,
  TError,
  StartHandoverMutationVariables,
  TContext
> => {
  const mutationKey = getStartHandoverMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof startHandover>>,
    StartHandoverMutationVariables
  > = (props) => {
    const { id, data } = props ?? {};

    return startHandover(id, data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type StartHandoverMutationResult = NonNullable<Awaited<ReturnType<typeof startHandover>>>;
export type StartHandoverMutationBody = StartInputBody;
export type StartHandoverMutationError = ErrorType<
  | StartHandover401
  | StartHandover403
  | StartHandover404
  | StartHandover409
  | StartHandover422
  | StartHandover500
  | StartHandover503
>;
export type StartHandoverMutationVariables = { id: string; data: StartInputBody };

/**
 * @summary Make a Worker the Controller. The Controller pauses and restarts to copy the library to it
 */
export const useStartHandover = <
  TError = ErrorType<
    | StartHandover401
    | StartHandover403
    | StartHandover404
    | StartHandover409
    | StartHandover422
    | StartHandover500
    | StartHandover503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof startHandover>>,
      TError,
      StartHandoverMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof startHandover>>,
  TError,
  StartHandoverMutationVariables,
  TContext
> => {
  return useMutation(getStartHandoverMutationOptions(options), queryClient);
};
export const getGetHandoverPreviewUrl = (id: string) => {
  return `/api/v1/nodes/${id}/handover/preview`;
};

/**
 * @summary Check whether a Worker can become the Controller, and what changes if it does
 */
export const getHandoverPreview = async (
  id: string,
  options?: Parameters<typeof apiFetch>[1],
): Promise<HandoverPreview> => {
  return apiFetch<HandoverPreview>(getGetHandoverPreviewUrl(id), {
    ...options,
    method: "GET",
  });
};

export const getGetHandoverPreviewQueryKey = (id: string) => {
  return [`/api/v1/nodes/${id}/handover/preview`] as const;
};

export const getGetHandoverPreviewSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof getHandoverPreview>>,
  TError = ErrorType<
    | GetHandoverPreview401
    | GetHandoverPreview403
    | GetHandoverPreview404
    | GetHandoverPreview409
    | GetHandoverPreview422
    | GetHandoverPreview500
    | GetHandoverPreview503
  >,
>(
  id: string,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getHandoverPreview>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getGetHandoverPreviewQueryKey(id);

  const queryFn: QueryFunction<Awaited<ReturnType<typeof getHandoverPreview>>> = ({ signal }) =>
    getHandoverPreview(id, { signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof getHandoverPreview>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type GetHandoverPreviewSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof getHandoverPreview>>
>;
export type GetHandoverPreviewSuspenseQueryError = ErrorType<
  | GetHandoverPreview401
  | GetHandoverPreview403
  | GetHandoverPreview404
  | GetHandoverPreview409
  | GetHandoverPreview422
  | GetHandoverPreview500
  | GetHandoverPreview503
>;

export function useGetHandoverPreviewSuspense<
  TData = Awaited<ReturnType<typeof getHandoverPreview>>,
  TError = ErrorType<
    | GetHandoverPreview401
    | GetHandoverPreview403
    | GetHandoverPreview404
    | GetHandoverPreview409
    | GetHandoverPreview422
    | GetHandoverPreview500
    | GetHandoverPreview503
  >,
>(
  id: string,
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getHandoverPreview>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetHandoverPreviewSuspense<
  TData = Awaited<ReturnType<typeof getHandoverPreview>>,
  TError = ErrorType<
    | GetHandoverPreview401
    | GetHandoverPreview403
    | GetHandoverPreview404
    | GetHandoverPreview409
    | GetHandoverPreview422
    | GetHandoverPreview500
    | GetHandoverPreview503
  >,
>(
  id: string,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getHandoverPreview>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetHandoverPreviewSuspense<
  TData = Awaited<ReturnType<typeof getHandoverPreview>>,
  TError = ErrorType<
    | GetHandoverPreview401
    | GetHandoverPreview403
    | GetHandoverPreview404
    | GetHandoverPreview409
    | GetHandoverPreview422
    | GetHandoverPreview500
    | GetHandoverPreview503
  >,
>(
  id: string,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getHandoverPreview>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary Check whether a Worker can become the Controller, and what changes if it does
 */

export function useGetHandoverPreviewSuspense<
  TData = Awaited<ReturnType<typeof getHandoverPreview>>,
  TError = ErrorType<
    | GetHandoverPreview401
    | GetHandoverPreview403
    | GetHandoverPreview404
    | GetHandoverPreview409
    | GetHandoverPreview422
    | GetHandoverPreview500
    | GetHandoverPreview503
  >,
>(
  id: string,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getHandoverPreview>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getGetHandoverPreviewSuspenseQueryOptions(id, options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}
