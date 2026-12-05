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
  AddNotificationConnection401,
  AddNotificationConnection403,
  AddNotificationConnection409,
  AddNotificationConnection422,
  AddNotificationConnection500,
  AddNotificationConnection503,
  BellInputBody,
  ConnectionsOutputBody,
  CreateMyConnection401,
  CreateMyConnection403,
  CreateMyConnection409,
  CreateMyConnection422,
  CreateMyConnection500,
  CreateMyConnection503,
  DeleteMyConnection401,
  DeleteMyConnection403,
  DeleteMyConnection404,
  DeleteMyConnection409,
  DeleteMyConnection422,
  DeleteMyConnection500,
  DeleteMyConnection503,
  DeleteNotificationConnection401,
  DeleteNotificationConnection403,
  DeleteNotificationConnection404,
  DeleteNotificationConnection409,
  DeleteNotificationConnection422,
  DeleteNotificationConnection500,
  DeleteNotificationConnection503,
  EditMyConnection401,
  EditMyConnection403,
  EditMyConnection404,
  EditMyConnection409,
  EditMyConnection422,
  EditMyConnection500,
  EditMyConnection503,
  EditMyEmail401,
  EditMyEmail403,
  EditMyEmail409,
  EditMyEmail422,
  EditMyEmail500,
  EditMyEmail503,
  EventsOutputBody,
  GetNotificationBell401,
  GetNotificationBell403,
  GetNotificationBell409,
  GetNotificationBell500,
  GetNotificationBell503,
  GetNotificationConnection401,
  GetNotificationConnection403,
  GetNotificationConnection404,
  GetNotificationConnection409,
  GetNotificationConnection422,
  GetNotificationConnection500,
  GetNotificationConnection503,
  GetNotificationSettings401,
  GetNotificationSettings403,
  GetNotificationSettings409,
  GetNotificationSettings500,
  GetNotificationSettings503,
  ListMyConnections401,
  ListMyConnections403,
  ListMyConnections409,
  ListMyConnections500,
  ListMyConnections503,
  ListMyNotificationProviders401,
  ListMyNotificationProviders403,
  ListMyNotificationProviders409,
  ListMyNotificationProviders500,
  ListMyNotificationProviders503,
  ListMyNotifications401,
  ListMyNotifications403,
  ListMyNotifications409,
  ListMyNotifications422,
  ListMyNotifications500,
  ListMyNotifications503,
  ListMyNotificationsParams,
  ListNotificationConnections401,
  ListNotificationConnections403,
  ListNotificationConnections409,
  ListNotificationConnections500,
  ListNotificationConnections503,
  ListNotificationEvents401,
  ListNotificationEvents403,
  ListNotificationEvents409,
  ListNotificationEvents500,
  ListNotificationEvents503,
  ListNotificationProviders401,
  ListNotificationProviders403,
  ListNotificationProviders409,
  ListNotificationProviders500,
  ListNotificationProviders503,
  ListNotifications401,
  ListNotifications403,
  ListNotifications409,
  ListNotifications422,
  ListNotifications500,
  ListNotifications503,
  ListNotificationsParams,
  MarkMyNotificationsSeen401,
  MarkMyNotificationsSeen403,
  MarkMyNotificationsSeen409,
  MarkMyNotificationsSeen422,
  MarkMyNotificationsSeen500,
  MarkMyNotificationsSeen503,
  MarkNotificationsSeen401,
  MarkNotificationsSeen403,
  MarkNotificationsSeen409,
  MarkNotificationsSeen422,
  MarkNotificationsSeen500,
  MarkNotificationsSeen503,
  NotificationsBell,
  NotificationsConnection,
  NotificationsDraftBody,
  NotificationsEditBody,
  NotificationsFeed,
  NotificationsMine,
  NotificationsMyConnection,
  NotificationsMyDraftBody,
  NotificationsMyEditBody,
  NotificationsMyEmail,
  NotificationsMyEmailBody,
  NotificationsMyFeed,
  NotificationsTestPassed,
  ProvidersOutputBody,
  SeenInputBody,
  SettingsInputBody,
  SettingsOutputBody,
  TestMyConnection401,
  TestMyConnection403,
  TestMyConnection404,
  TestMyConnection409,
  TestMyConnection422,
  TestMyConnection500,
  TestMyConnection503,
  TestMyConnectionDraft401,
  TestMyConnectionDraft403,
  TestMyConnectionDraft409,
  TestMyConnectionDraft422,
  TestMyConnectionDraft500,
  TestMyConnectionDraft503,
  TestMyEmail401,
  TestMyEmail403,
  TestMyEmail409,
  TestMyEmail422,
  TestMyEmail500,
  TestMyEmail503,
  TestNotificationConnection401,
  TestNotificationConnection403,
  TestNotificationConnection404,
  TestNotificationConnection409,
  TestNotificationConnection422,
  TestNotificationConnection500,
  TestNotificationConnection503,
  TestNotificationDraft401,
  TestNotificationDraft403,
  TestNotificationDraft409,
  TestNotificationDraft422,
  TestNotificationDraft500,
  TestNotificationDraft503,
  UpdateNotificationBell401,
  UpdateNotificationBell403,
  UpdateNotificationBell409,
  UpdateNotificationBell422,
  UpdateNotificationBell500,
  UpdateNotificationBell503,
  UpdateNotificationConnection401,
  UpdateNotificationConnection403,
  UpdateNotificationConnection404,
  UpdateNotificationConnection409,
  UpdateNotificationConnection422,
  UpdateNotificationConnection500,
  UpdateNotificationConnection503,
  UpdateNotificationSettings401,
  UpdateNotificationSettings403,
  UpdateNotificationSettings409,
  UpdateNotificationSettings422,
  UpdateNotificationSettings500,
  UpdateNotificationSettings503,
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

export const getListMyNotificationsUrl = (params?: ListMyNotificationsParams) => {
  const normalizedParams = new URLSearchParams();

  Object.entries(params || {}).forEach(([key, value]) => {
    if (value !== undefined) {
      normalizedParams.append(key, value === null ? "null" : String(value));
    }
  });

  const stringifiedParams = normalizedParams.toString();

  return stringifiedParams.length > 0
    ? `/api/v1/account/notifications?${stringifiedParams}`
    : `/api/v1/account/notifications`;
};

/**
 * @summary List your notifications, newest first, with how many are unread
 */
export const listMyNotifications = async (
  params?: ListMyNotificationsParams,
  options?: Parameters<typeof apiFetch>[1],
): Promise<NotificationsMyFeed> => {
  return apiFetch<NotificationsMyFeed>(getListMyNotificationsUrl(params), {
    ...options,
    method: "GET",
  });
};

export const getListMyNotificationsQueryKey = (params?: ListMyNotificationsParams) => {
  return [`/api/v1/account/notifications`, ...(params ? [params] : [])] as const;
};

export const getListMyNotificationsSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof listMyNotifications>>,
  TError = ErrorType<
    | ListMyNotifications401
    | ListMyNotifications403
    | ListMyNotifications409
    | ListMyNotifications422
    | ListMyNotifications500
    | ListMyNotifications503
  >,
>(
  params?: ListMyNotificationsParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMyNotifications>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getListMyNotificationsQueryKey(params);

  const queryFn: QueryFunction<Awaited<ReturnType<typeof listMyNotifications>>> = ({ signal }) =>
    listMyNotifications(params, { signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMyNotifications>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type ListMyNotificationsSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof listMyNotifications>>
>;
export type ListMyNotificationsSuspenseQueryError = ErrorType<
  | ListMyNotifications401
  | ListMyNotifications403
  | ListMyNotifications409
  | ListMyNotifications422
  | ListMyNotifications500
  | ListMyNotifications503
>;

export function useListMyNotificationsSuspense<
  TData = Awaited<ReturnType<typeof listMyNotifications>>,
  TError = ErrorType<
    | ListMyNotifications401
    | ListMyNotifications403
    | ListMyNotifications409
    | ListMyNotifications422
    | ListMyNotifications500
    | ListMyNotifications503
  >,
>(
  params: undefined | ListMyNotificationsParams,
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMyNotifications>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListMyNotificationsSuspense<
  TData = Awaited<ReturnType<typeof listMyNotifications>>,
  TError = ErrorType<
    | ListMyNotifications401
    | ListMyNotifications403
    | ListMyNotifications409
    | ListMyNotifications422
    | ListMyNotifications500
    | ListMyNotifications503
  >,
>(
  params?: ListMyNotificationsParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMyNotifications>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListMyNotificationsSuspense<
  TData = Awaited<ReturnType<typeof listMyNotifications>>,
  TError = ErrorType<
    | ListMyNotifications401
    | ListMyNotifications403
    | ListMyNotifications409
    | ListMyNotifications422
    | ListMyNotifications500
    | ListMyNotifications503
  >,
>(
  params?: ListMyNotificationsParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMyNotifications>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary List your notifications, newest first, with how many are unread
 */

export function useListMyNotificationsSuspense<
  TData = Awaited<ReturnType<typeof listMyNotifications>>,
  TError = ErrorType<
    | ListMyNotifications401
    | ListMyNotifications403
    | ListMyNotifications409
    | ListMyNotifications422
    | ListMyNotifications500
    | ListMyNotifications503
  >,
>(
  params?: ListMyNotificationsParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMyNotifications>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getListMyNotificationsSuspenseQueryOptions(params, options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getListMyConnectionsUrl = () => {
  return `/api/v1/account/notifications/connections`;
};

/**
 * @summary List your Email and your connections, each with whether it is sending, and the switches they can have on
 */
export const listMyConnections = async (
  options?: Parameters<typeof apiFetch>[1],
): Promise<NotificationsMine> => {
  return apiFetch<NotificationsMine>(getListMyConnectionsUrl(), {
    ...options,
    method: "GET",
  });
};

export const getListMyConnectionsQueryKey = () => {
  return [`/api/v1/account/notifications/connections`] as const;
};

export const getListMyConnectionsSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof listMyConnections>>,
  TError = ErrorType<
    | ListMyConnections401
    | ListMyConnections403
    | ListMyConnections409
    | ListMyConnections500
    | ListMyConnections503
  >,
>(options?: {
  query?: Partial<
    UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMyConnections>>, TError, TData>
  >;
  request?: SecondParameter<typeof apiFetch>;
}) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getListMyConnectionsQueryKey();

  const queryFn: QueryFunction<Awaited<ReturnType<typeof listMyConnections>>> = ({ signal }) =>
    listMyConnections({ signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMyConnections>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type ListMyConnectionsSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof listMyConnections>>
>;
export type ListMyConnectionsSuspenseQueryError = ErrorType<
  | ListMyConnections401
  | ListMyConnections403
  | ListMyConnections409
  | ListMyConnections500
  | ListMyConnections503
>;

export function useListMyConnectionsSuspense<
  TData = Awaited<ReturnType<typeof listMyConnections>>,
  TError = ErrorType<
    | ListMyConnections401
    | ListMyConnections403
    | ListMyConnections409
    | ListMyConnections500
    | ListMyConnections503
  >,
>(
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMyConnections>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListMyConnectionsSuspense<
  TData = Awaited<ReturnType<typeof listMyConnections>>,
  TError = ErrorType<
    | ListMyConnections401
    | ListMyConnections403
    | ListMyConnections409
    | ListMyConnections500
    | ListMyConnections503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMyConnections>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListMyConnectionsSuspense<
  TData = Awaited<ReturnType<typeof listMyConnections>>,
  TError = ErrorType<
    | ListMyConnections401
    | ListMyConnections403
    | ListMyConnections409
    | ListMyConnections500
    | ListMyConnections503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMyConnections>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary List your Email and your connections, each with whether it is sending, and the switches they can have on
 */

export function useListMyConnectionsSuspense<
  TData = Awaited<ReturnType<typeof listMyConnections>>,
  TError = ErrorType<
    | ListMyConnections401
    | ListMyConnections403
    | ListMyConnections409
    | ListMyConnections500
    | ListMyConnections503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMyConnections>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getListMyConnectionsSuspenseQueryOptions(options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getCreateMyConnectionUrl = () => {
  return `/api/v1/account/notifications/connections`;
};

/**
 * @summary Add a connection of yours
 */
export const createMyConnection = async (
  notificationsMyDraftBody: NotificationsMyDraftBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<NotificationsMyConnection> => {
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
  return apiFetch<NotificationsMyConnection>(getCreateMyConnectionUrl(), {
    ...options,
    method: "POST",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(notificationsMyDraftBody),
  });
};

export const getCreateMyConnectionMutationKey = () => ["createMyConnection"] as const;

export const getCreateMyConnectionMutationOptions = <
  TError = ErrorType<
    | CreateMyConnection401
    | CreateMyConnection403
    | CreateMyConnection409
    | CreateMyConnection422
    | CreateMyConnection500
    | CreateMyConnection503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof createMyConnection>>,
    TError,
    CreateMyConnectionMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof createMyConnection>>,
  TError,
  CreateMyConnectionMutationVariables,
  TContext
> => {
  const mutationKey = getCreateMyConnectionMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof createMyConnection>>,
    CreateMyConnectionMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return createMyConnection(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type CreateMyConnectionMutationResult = NonNullable<
  Awaited<ReturnType<typeof createMyConnection>>
>;
export type CreateMyConnectionMutationBody = NotificationsMyDraftBody;
export type CreateMyConnectionMutationError = ErrorType<
  | CreateMyConnection401
  | CreateMyConnection403
  | CreateMyConnection409
  | CreateMyConnection422
  | CreateMyConnection500
  | CreateMyConnection503
>;
export type CreateMyConnectionMutationVariables = { data: NotificationsMyDraftBody };

/**
 * @summary Add a connection of yours
 */
export const useCreateMyConnection = <
  TError = ErrorType<
    | CreateMyConnection401
    | CreateMyConnection403
    | CreateMyConnection409
    | CreateMyConnection422
    | CreateMyConnection500
    | CreateMyConnection503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof createMyConnection>>,
      TError,
      CreateMyConnectionMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof createMyConnection>>,
  TError,
  CreateMyConnectionMutationVariables,
  TContext
> => {
  return useMutation(getCreateMyConnectionMutationOptions(options), queryClient);
};
export const getTestMyConnectionDraftUrl = () => {
  return `/api/v1/account/notifications/connections/test`;
};

/**
 * @summary Send a Test message to a connection of yours that isn't saved yet
 */
export const testMyConnectionDraft = async (
  notificationsMyDraftBody: NotificationsMyDraftBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<NotificationsTestPassed> => {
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
  return apiFetch<NotificationsTestPassed>(getTestMyConnectionDraftUrl(), {
    ...options,
    method: "POST",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(notificationsMyDraftBody),
  });
};

export const getTestMyConnectionDraftMutationKey = () => ["testMyConnectionDraft"] as const;

export const getTestMyConnectionDraftMutationOptions = <
  TError = ErrorType<
    | TestMyConnectionDraft401
    | TestMyConnectionDraft403
    | TestMyConnectionDraft409
    | TestMyConnectionDraft422
    | TestMyConnectionDraft500
    | TestMyConnectionDraft503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof testMyConnectionDraft>>,
    TError,
    TestMyConnectionDraftMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof testMyConnectionDraft>>,
  TError,
  TestMyConnectionDraftMutationVariables,
  TContext
> => {
  const mutationKey = getTestMyConnectionDraftMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof testMyConnectionDraft>>,
    TestMyConnectionDraftMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return testMyConnectionDraft(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type TestMyConnectionDraftMutationResult = NonNullable<
  Awaited<ReturnType<typeof testMyConnectionDraft>>
>;
export type TestMyConnectionDraftMutationBody = NotificationsMyDraftBody;
export type TestMyConnectionDraftMutationError = ErrorType<
  | TestMyConnectionDraft401
  | TestMyConnectionDraft403
  | TestMyConnectionDraft409
  | TestMyConnectionDraft422
  | TestMyConnectionDraft500
  | TestMyConnectionDraft503
>;
export type TestMyConnectionDraftMutationVariables = { data: NotificationsMyDraftBody };

/**
 * @summary Send a Test message to a connection of yours that isn't saved yet
 */
export const useTestMyConnectionDraft = <
  TError = ErrorType<
    | TestMyConnectionDraft401
    | TestMyConnectionDraft403
    | TestMyConnectionDraft409
    | TestMyConnectionDraft422
    | TestMyConnectionDraft500
    | TestMyConnectionDraft503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof testMyConnectionDraft>>,
      TError,
      TestMyConnectionDraftMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof testMyConnectionDraft>>,
  TError,
  TestMyConnectionDraftMutationVariables,
  TContext
> => {
  return useMutation(getTestMyConnectionDraftMutationOptions(options), queryClient);
};
export const getDeleteMyConnectionUrl = (id: string) => {
  return `/api/v1/account/notifications/connections/${id}`;
};

/**
 * @summary Delete a connection of yours, whose waiting messages aren't sent
 */
export const deleteMyConnection = async (
  id: string,
  options?: Parameters<typeof apiFetch>[1],
): Promise<void> => {
  return apiFetch<void>(getDeleteMyConnectionUrl(id), {
    ...options,
    method: "DELETE",
  });
};

export const getDeleteMyConnectionMutationKey = () => ["deleteMyConnection"] as const;

export const getDeleteMyConnectionMutationOptions = <
  TError = ErrorType<
    | DeleteMyConnection401
    | DeleteMyConnection403
    | DeleteMyConnection404
    | DeleteMyConnection409
    | DeleteMyConnection422
    | DeleteMyConnection500
    | DeleteMyConnection503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof deleteMyConnection>>,
    TError,
    DeleteMyConnectionMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof deleteMyConnection>>,
  TError,
  DeleteMyConnectionMutationVariables,
  TContext
> => {
  const mutationKey = getDeleteMyConnectionMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof deleteMyConnection>>,
    DeleteMyConnectionMutationVariables
  > = (props) => {
    const { id } = props ?? {};

    return deleteMyConnection(id, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type DeleteMyConnectionMutationResult = NonNullable<
  Awaited<ReturnType<typeof deleteMyConnection>>
>;

export type DeleteMyConnectionMutationError = ErrorType<
  | DeleteMyConnection401
  | DeleteMyConnection403
  | DeleteMyConnection404
  | DeleteMyConnection409
  | DeleteMyConnection422
  | DeleteMyConnection500
  | DeleteMyConnection503
>;
export type DeleteMyConnectionMutationVariables = { id: string };

/**
 * @summary Delete a connection of yours, whose waiting messages aren't sent
 */
export const useDeleteMyConnection = <
  TError = ErrorType<
    | DeleteMyConnection401
    | DeleteMyConnection403
    | DeleteMyConnection404
    | DeleteMyConnection409
    | DeleteMyConnection422
    | DeleteMyConnection500
    | DeleteMyConnection503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof deleteMyConnection>>,
      TError,
      DeleteMyConnectionMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof deleteMyConnection>>,
  TError,
  DeleteMyConnectionMutationVariables,
  TContext
> => {
  return useMutation(getDeleteMyConnectionMutationOptions(options), queryClient);
};
export const getEditMyConnectionUrl = (id: string) => {
  return `/api/v1/account/notifications/connections/${id}`;
};

/**
 * @summary Change a connection of yours, which also sends the messages it held while paused
 */
export const editMyConnection = async (
  id: string,
  notificationsMyEditBody: NotificationsMyEditBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<NotificationsMyConnection> => {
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
  return apiFetch<NotificationsMyConnection>(getEditMyConnectionUrl(id), {
    ...options,
    method: "PATCH",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(notificationsMyEditBody),
  });
};

export const getEditMyConnectionMutationKey = () => ["editMyConnection"] as const;

export const getEditMyConnectionMutationOptions = <
  TError = ErrorType<
    | EditMyConnection401
    | EditMyConnection403
    | EditMyConnection404
    | EditMyConnection409
    | EditMyConnection422
    | EditMyConnection500
    | EditMyConnection503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof editMyConnection>>,
    TError,
    EditMyConnectionMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof editMyConnection>>,
  TError,
  EditMyConnectionMutationVariables,
  TContext
> => {
  const mutationKey = getEditMyConnectionMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof editMyConnection>>,
    EditMyConnectionMutationVariables
  > = (props) => {
    const { id, data } = props ?? {};

    return editMyConnection(id, data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type EditMyConnectionMutationResult = NonNullable<
  Awaited<ReturnType<typeof editMyConnection>>
>;
export type EditMyConnectionMutationBody = NotificationsMyEditBody;
export type EditMyConnectionMutationError = ErrorType<
  | EditMyConnection401
  | EditMyConnection403
  | EditMyConnection404
  | EditMyConnection409
  | EditMyConnection422
  | EditMyConnection500
  | EditMyConnection503
>;
export type EditMyConnectionMutationVariables = { id: string; data: NotificationsMyEditBody };

/**
 * @summary Change a connection of yours, which also sends the messages it held while paused
 */
export const useEditMyConnection = <
  TError = ErrorType<
    | EditMyConnection401
    | EditMyConnection403
    | EditMyConnection404
    | EditMyConnection409
    | EditMyConnection422
    | EditMyConnection500
    | EditMyConnection503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof editMyConnection>>,
      TError,
      EditMyConnectionMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof editMyConnection>>,
  TError,
  EditMyConnectionMutationVariables,
  TContext
> => {
  return useMutation(getEditMyConnectionMutationOptions(options), queryClient);
};
export const getTestMyConnectionUrl = (id: string) => {
  return `/api/v1/account/notifications/connections/${id}/test`;
};

/**
 * @summary Send a Test message to a connection of yours, with any unsaved edits applied
 */
export const testMyConnection = async (
  id: string,
  notificationsMyEditBody: NotificationsMyEditBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<NotificationsTestPassed> => {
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
  return apiFetch<NotificationsTestPassed>(getTestMyConnectionUrl(id), {
    ...options,
    method: "POST",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(notificationsMyEditBody),
  });
};

export const getTestMyConnectionMutationKey = () => ["testMyConnection"] as const;

export const getTestMyConnectionMutationOptions = <
  TError = ErrorType<
    | TestMyConnection401
    | TestMyConnection403
    | TestMyConnection404
    | TestMyConnection409
    | TestMyConnection422
    | TestMyConnection500
    | TestMyConnection503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof testMyConnection>>,
    TError,
    TestMyConnectionMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof testMyConnection>>,
  TError,
  TestMyConnectionMutationVariables,
  TContext
> => {
  const mutationKey = getTestMyConnectionMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof testMyConnection>>,
    TestMyConnectionMutationVariables
  > = (props) => {
    const { id, data } = props ?? {};

    return testMyConnection(id, data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type TestMyConnectionMutationResult = NonNullable<
  Awaited<ReturnType<typeof testMyConnection>>
>;
export type TestMyConnectionMutationBody = NotificationsMyEditBody;
export type TestMyConnectionMutationError = ErrorType<
  | TestMyConnection401
  | TestMyConnection403
  | TestMyConnection404
  | TestMyConnection409
  | TestMyConnection422
  | TestMyConnection500
  | TestMyConnection503
>;
export type TestMyConnectionMutationVariables = { id: string; data: NotificationsMyEditBody };

/**
 * @summary Send a Test message to a connection of yours, with any unsaved edits applied
 */
export const useTestMyConnection = <
  TError = ErrorType<
    | TestMyConnection401
    | TestMyConnection403
    | TestMyConnection404
    | TestMyConnection409
    | TestMyConnection422
    | TestMyConnection500
    | TestMyConnection503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof testMyConnection>>,
      TError,
      TestMyConnectionMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof testMyConnection>>,
  TError,
  TestMyConnectionMutationVariables,
  TContext
> => {
  return useMutation(getTestMyConnectionMutationOptions(options), queryClient);
};
export const getEditMyEmailUrl = () => {
  return `/api/v1/account/notifications/email`;
};

/**
 * @summary Choose what your Email gets
 */
export const editMyEmail = async (
  notificationsMyEmailBody: NotificationsMyEmailBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<NotificationsMyEmail> => {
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
  return apiFetch<NotificationsMyEmail>(getEditMyEmailUrl(), {
    ...options,
    method: "PATCH",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(notificationsMyEmailBody),
  });
};

export const getEditMyEmailMutationKey = () => ["editMyEmail"] as const;

export const getEditMyEmailMutationOptions = <
  TError = ErrorType<
    | EditMyEmail401
    | EditMyEmail403
    | EditMyEmail409
    | EditMyEmail422
    | EditMyEmail500
    | EditMyEmail503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof editMyEmail>>,
    TError,
    EditMyEmailMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof editMyEmail>>,
  TError,
  EditMyEmailMutationVariables,
  TContext
> => {
  const mutationKey = getEditMyEmailMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof editMyEmail>>,
    EditMyEmailMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return editMyEmail(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type EditMyEmailMutationResult = NonNullable<Awaited<ReturnType<typeof editMyEmail>>>;
export type EditMyEmailMutationBody = NotificationsMyEmailBody;
export type EditMyEmailMutationError = ErrorType<
  | EditMyEmail401
  | EditMyEmail403
  | EditMyEmail409
  | EditMyEmail422
  | EditMyEmail500
  | EditMyEmail503
>;
export type EditMyEmailMutationVariables = { data: NotificationsMyEmailBody };

/**
 * @summary Choose what your Email gets
 */
export const useEditMyEmail = <
  TError = ErrorType<
    | EditMyEmail401
    | EditMyEmail403
    | EditMyEmail409
    | EditMyEmail422
    | EditMyEmail500
    | EditMyEmail503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof editMyEmail>>,
      TError,
      EditMyEmailMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof editMyEmail>>,
  TError,
  EditMyEmailMutationVariables,
  TContext
> => {
  return useMutation(getEditMyEmailMutationOptions(options), queryClient);
};
export const getTestMyEmailUrl = () => {
  return `/api/v1/account/notifications/email/test`;
};

/**
 * @summary Send a Test message to your email address
 */
export const testMyEmail = async (
  options?: Parameters<typeof apiFetch>[1],
): Promise<NotificationsTestPassed> => {
  return apiFetch<NotificationsTestPassed>(getTestMyEmailUrl(), {
    ...options,
    method: "POST",
  });
};

export const getTestMyEmailMutationKey = () => ["testMyEmail"] as const;

export const getTestMyEmailMutationOptions = <
  TError = ErrorType<
    | TestMyEmail401
    | TestMyEmail403
    | TestMyEmail409
    | TestMyEmail422
    | TestMyEmail500
    | TestMyEmail503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<Awaited<ReturnType<typeof testMyEmail>>, TError, void, TContext>;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<Awaited<ReturnType<typeof testMyEmail>>, TError, void, TContext> => {
  const mutationKey = getTestMyEmailMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<Awaited<ReturnType<typeof testMyEmail>>, void> = () => {
    return testMyEmail(requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type TestMyEmailMutationResult = NonNullable<Awaited<ReturnType<typeof testMyEmail>>>;

export type TestMyEmailMutationError = ErrorType<
  | TestMyEmail401
  | TestMyEmail403
  | TestMyEmail409
  | TestMyEmail422
  | TestMyEmail500
  | TestMyEmail503
>;

/**
 * @summary Send a Test message to your email address
 */
export const useTestMyEmail = <
  TError = ErrorType<
    | TestMyEmail401
    | TestMyEmail403
    | TestMyEmail409
    | TestMyEmail422
    | TestMyEmail500
    | TestMyEmail503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<Awaited<ReturnType<typeof testMyEmail>>, TError, void, TContext>;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<Awaited<ReturnType<typeof testMyEmail>>, TError, void, TContext> => {
  return useMutation(getTestMyEmailMutationOptions(options), queryClient);
};
export const getListMyNotificationProvidersUrl = () => {
  return `/api/v1/account/notifications/providers`;
};

/**
 * @summary List the providers you can add a connection for, each with its fields
 */
export const listMyNotificationProviders = async (
  options?: Parameters<typeof apiFetch>[1],
): Promise<ProvidersOutputBody> => {
  return apiFetch<ProvidersOutputBody>(getListMyNotificationProvidersUrl(), {
    ...options,
    method: "GET",
  });
};

export const getListMyNotificationProvidersQueryKey = () => {
  return [`/api/v1/account/notifications/providers`] as const;
};

export const getListMyNotificationProvidersSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof listMyNotificationProviders>>,
  TError = ErrorType<
    | ListMyNotificationProviders401
    | ListMyNotificationProviders403
    | ListMyNotificationProviders409
    | ListMyNotificationProviders500
    | ListMyNotificationProviders503
  >,
>(options?: {
  query?: Partial<
    UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMyNotificationProviders>>, TError, TData>
  >;
  request?: SecondParameter<typeof apiFetch>;
}) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getListMyNotificationProvidersQueryKey();

  const queryFn: QueryFunction<Awaited<ReturnType<typeof listMyNotificationProviders>>> = ({
    signal,
  }) => listMyNotificationProviders({ signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<
    Awaited<ReturnType<typeof listMyNotificationProviders>>,
    TError,
    TData
  > & { queryKey: DataTag<QueryKey, TData, TError> } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type ListMyNotificationProvidersSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof listMyNotificationProviders>>
>;
export type ListMyNotificationProvidersSuspenseQueryError = ErrorType<
  | ListMyNotificationProviders401
  | ListMyNotificationProviders403
  | ListMyNotificationProviders409
  | ListMyNotificationProviders500
  | ListMyNotificationProviders503
>;

export function useListMyNotificationProvidersSuspense<
  TData = Awaited<ReturnType<typeof listMyNotificationProviders>>,
  TError = ErrorType<
    | ListMyNotificationProviders401
    | ListMyNotificationProviders403
    | ListMyNotificationProviders409
    | ListMyNotificationProviders500
    | ListMyNotificationProviders503
  >,
>(
  options: {
    query: Partial<
      UseSuspenseQueryOptions<
        Awaited<ReturnType<typeof listMyNotificationProviders>>,
        TError,
        TData
      >
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListMyNotificationProvidersSuspense<
  TData = Awaited<ReturnType<typeof listMyNotificationProviders>>,
  TError = ErrorType<
    | ListMyNotificationProviders401
    | ListMyNotificationProviders403
    | ListMyNotificationProviders409
    | ListMyNotificationProviders500
    | ListMyNotificationProviders503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<
        Awaited<ReturnType<typeof listMyNotificationProviders>>,
        TError,
        TData
      >
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListMyNotificationProvidersSuspense<
  TData = Awaited<ReturnType<typeof listMyNotificationProviders>>,
  TError = ErrorType<
    | ListMyNotificationProviders401
    | ListMyNotificationProviders403
    | ListMyNotificationProviders409
    | ListMyNotificationProviders500
    | ListMyNotificationProviders503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<
        Awaited<ReturnType<typeof listMyNotificationProviders>>,
        TError,
        TData
      >
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary List the providers you can add a connection for, each with its fields
 */

export function useListMyNotificationProvidersSuspense<
  TData = Awaited<ReturnType<typeof listMyNotificationProviders>>,
  TError = ErrorType<
    | ListMyNotificationProviders401
    | ListMyNotificationProviders403
    | ListMyNotificationProviders409
    | ListMyNotificationProviders500
    | ListMyNotificationProviders503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<
        Awaited<ReturnType<typeof listMyNotificationProviders>>,
        TError,
        TData
      >
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getListMyNotificationProvidersSuspenseQueryOptions(options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getMarkMyNotificationsSeenUrl = () => {
  return `/api/v1/account/notifications/seen`;
};

/**
 * @summary Mark your notifications up to through as read
 */
export const markMyNotificationsSeen = async (
  seenInputBody: SeenInputBody,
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
  return apiFetch<void>(getMarkMyNotificationsSeenUrl(), {
    ...options,
    method: "POST",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(seenInputBody),
  });
};

export const getMarkMyNotificationsSeenMutationKey = () => ["markMyNotificationsSeen"] as const;

export const getMarkMyNotificationsSeenMutationOptions = <
  TError = ErrorType<
    | MarkMyNotificationsSeen401
    | MarkMyNotificationsSeen403
    | MarkMyNotificationsSeen409
    | MarkMyNotificationsSeen422
    | MarkMyNotificationsSeen500
    | MarkMyNotificationsSeen503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof markMyNotificationsSeen>>,
    TError,
    MarkMyNotificationsSeenMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof markMyNotificationsSeen>>,
  TError,
  MarkMyNotificationsSeenMutationVariables,
  TContext
> => {
  const mutationKey = getMarkMyNotificationsSeenMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof markMyNotificationsSeen>>,
    MarkMyNotificationsSeenMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return markMyNotificationsSeen(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type MarkMyNotificationsSeenMutationResult = NonNullable<
  Awaited<ReturnType<typeof markMyNotificationsSeen>>
>;
export type MarkMyNotificationsSeenMutationBody = SeenInputBody;
export type MarkMyNotificationsSeenMutationError = ErrorType<
  | MarkMyNotificationsSeen401
  | MarkMyNotificationsSeen403
  | MarkMyNotificationsSeen409
  | MarkMyNotificationsSeen422
  | MarkMyNotificationsSeen500
  | MarkMyNotificationsSeen503
>;
export type MarkMyNotificationsSeenMutationVariables = { data: SeenInputBody };

/**
 * @summary Mark your notifications up to through as read
 */
export const useMarkMyNotificationsSeen = <
  TError = ErrorType<
    | MarkMyNotificationsSeen401
    | MarkMyNotificationsSeen403
    | MarkMyNotificationsSeen409
    | MarkMyNotificationsSeen422
    | MarkMyNotificationsSeen500
    | MarkMyNotificationsSeen503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof markMyNotificationsSeen>>,
      TError,
      MarkMyNotificationsSeenMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof markMyNotificationsSeen>>,
  TError,
  MarkMyNotificationsSeenMutationVariables,
  TContext
> => {
  return useMutation(getMarkMyNotificationsSeenMutationOptions(options), queryClient);
};
export const getGetNotificationBellUrl = () => {
  return `/api/v1/notifications/bell`;
};

/**
 * @summary Get the events the bell shows
 */
export const getNotificationBell = async (
  options?: Parameters<typeof apiFetch>[1],
): Promise<NotificationsBell> => {
  return apiFetch<NotificationsBell>(getGetNotificationBellUrl(), {
    ...options,
    method: "GET",
  });
};

export const getGetNotificationBellQueryKey = () => {
  return [`/api/v1/notifications/bell`] as const;
};

export const getGetNotificationBellSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof getNotificationBell>>,
  TError = ErrorType<
    | GetNotificationBell401
    | GetNotificationBell403
    | GetNotificationBell409
    | GetNotificationBell500
    | GetNotificationBell503
  >,
>(options?: {
  query?: Partial<
    UseSuspenseQueryOptions<Awaited<ReturnType<typeof getNotificationBell>>, TError, TData>
  >;
  request?: SecondParameter<typeof apiFetch>;
}) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getGetNotificationBellQueryKey();

  const queryFn: QueryFunction<Awaited<ReturnType<typeof getNotificationBell>>> = ({ signal }) =>
    getNotificationBell({ signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof getNotificationBell>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type GetNotificationBellSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof getNotificationBell>>
>;
export type GetNotificationBellSuspenseQueryError = ErrorType<
  | GetNotificationBell401
  | GetNotificationBell403
  | GetNotificationBell409
  | GetNotificationBell500
  | GetNotificationBell503
>;

export function useGetNotificationBellSuspense<
  TData = Awaited<ReturnType<typeof getNotificationBell>>,
  TError = ErrorType<
    | GetNotificationBell401
    | GetNotificationBell403
    | GetNotificationBell409
    | GetNotificationBell500
    | GetNotificationBell503
  >,
>(
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getNotificationBell>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetNotificationBellSuspense<
  TData = Awaited<ReturnType<typeof getNotificationBell>>,
  TError = ErrorType<
    | GetNotificationBell401
    | GetNotificationBell403
    | GetNotificationBell409
    | GetNotificationBell500
    | GetNotificationBell503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getNotificationBell>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetNotificationBellSuspense<
  TData = Awaited<ReturnType<typeof getNotificationBell>>,
  TError = ErrorType<
    | GetNotificationBell401
    | GetNotificationBell403
    | GetNotificationBell409
    | GetNotificationBell500
    | GetNotificationBell503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getNotificationBell>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary Get the events the bell shows
 */

export function useGetNotificationBellSuspense<
  TData = Awaited<ReturnType<typeof getNotificationBell>>,
  TError = ErrorType<
    | GetNotificationBell401
    | GetNotificationBell403
    | GetNotificationBell409
    | GetNotificationBell500
    | GetNotificationBell503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getNotificationBell>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getGetNotificationBellSuspenseQueryOptions(options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getUpdateNotificationBellUrl = () => {
  return `/api/v1/notifications/bell`;
};

/**
 * @summary Change the events the bell shows from now on
 */
export const updateNotificationBell = async (
  bellInputBody: BellInputBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<NotificationsBell> => {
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
  return apiFetch<NotificationsBell>(getUpdateNotificationBellUrl(), {
    ...options,
    method: "PATCH",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(bellInputBody),
  });
};

export const getUpdateNotificationBellMutationKey = () => ["updateNotificationBell"] as const;

export const getUpdateNotificationBellMutationOptions = <
  TError = ErrorType<
    | UpdateNotificationBell401
    | UpdateNotificationBell403
    | UpdateNotificationBell409
    | UpdateNotificationBell422
    | UpdateNotificationBell500
    | UpdateNotificationBell503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof updateNotificationBell>>,
    TError,
    UpdateNotificationBellMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof updateNotificationBell>>,
  TError,
  UpdateNotificationBellMutationVariables,
  TContext
> => {
  const mutationKey = getUpdateNotificationBellMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof updateNotificationBell>>,
    UpdateNotificationBellMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return updateNotificationBell(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type UpdateNotificationBellMutationResult = NonNullable<
  Awaited<ReturnType<typeof updateNotificationBell>>
>;
export type UpdateNotificationBellMutationBody = BellInputBody;
export type UpdateNotificationBellMutationError = ErrorType<
  | UpdateNotificationBell401
  | UpdateNotificationBell403
  | UpdateNotificationBell409
  | UpdateNotificationBell422
  | UpdateNotificationBell500
  | UpdateNotificationBell503
>;
export type UpdateNotificationBellMutationVariables = { data: BellInputBody };

/**
 * @summary Change the events the bell shows from now on
 */
export const useUpdateNotificationBell = <
  TError = ErrorType<
    | UpdateNotificationBell401
    | UpdateNotificationBell403
    | UpdateNotificationBell409
    | UpdateNotificationBell422
    | UpdateNotificationBell500
    | UpdateNotificationBell503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof updateNotificationBell>>,
      TError,
      UpdateNotificationBellMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof updateNotificationBell>>,
  TError,
  UpdateNotificationBellMutationVariables,
  TContext
> => {
  return useMutation(getUpdateNotificationBellMutationOptions(options), queryClient);
};
export const getListNotificationConnectionsUrl = () => {
  return `/api/v1/notifications/connections`;
};

/**
 * @summary List the notification connections, each with whether it is sending
 */
export const listNotificationConnections = async (
  options?: Parameters<typeof apiFetch>[1],
): Promise<ConnectionsOutputBody> => {
  return apiFetch<ConnectionsOutputBody>(getListNotificationConnectionsUrl(), {
    ...options,
    method: "GET",
  });
};

export const getListNotificationConnectionsQueryKey = () => {
  return [`/api/v1/notifications/connections`] as const;
};

export const getListNotificationConnectionsSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof listNotificationConnections>>,
  TError = ErrorType<
    | ListNotificationConnections401
    | ListNotificationConnections403
    | ListNotificationConnections409
    | ListNotificationConnections500
    | ListNotificationConnections503
  >,
>(options?: {
  query?: Partial<
    UseSuspenseQueryOptions<Awaited<ReturnType<typeof listNotificationConnections>>, TError, TData>
  >;
  request?: SecondParameter<typeof apiFetch>;
}) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getListNotificationConnectionsQueryKey();

  const queryFn: QueryFunction<Awaited<ReturnType<typeof listNotificationConnections>>> = ({
    signal,
  }) => listNotificationConnections({ signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<
    Awaited<ReturnType<typeof listNotificationConnections>>,
    TError,
    TData
  > & { queryKey: DataTag<QueryKey, TData, TError> } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type ListNotificationConnectionsSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof listNotificationConnections>>
>;
export type ListNotificationConnectionsSuspenseQueryError = ErrorType<
  | ListNotificationConnections401
  | ListNotificationConnections403
  | ListNotificationConnections409
  | ListNotificationConnections500
  | ListNotificationConnections503
>;

export function useListNotificationConnectionsSuspense<
  TData = Awaited<ReturnType<typeof listNotificationConnections>>,
  TError = ErrorType<
    | ListNotificationConnections401
    | ListNotificationConnections403
    | ListNotificationConnections409
    | ListNotificationConnections500
    | ListNotificationConnections503
  >,
>(
  options: {
    query: Partial<
      UseSuspenseQueryOptions<
        Awaited<ReturnType<typeof listNotificationConnections>>,
        TError,
        TData
      >
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListNotificationConnectionsSuspense<
  TData = Awaited<ReturnType<typeof listNotificationConnections>>,
  TError = ErrorType<
    | ListNotificationConnections401
    | ListNotificationConnections403
    | ListNotificationConnections409
    | ListNotificationConnections500
    | ListNotificationConnections503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<
        Awaited<ReturnType<typeof listNotificationConnections>>,
        TError,
        TData
      >
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListNotificationConnectionsSuspense<
  TData = Awaited<ReturnType<typeof listNotificationConnections>>,
  TError = ErrorType<
    | ListNotificationConnections401
    | ListNotificationConnections403
    | ListNotificationConnections409
    | ListNotificationConnections500
    | ListNotificationConnections503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<
        Awaited<ReturnType<typeof listNotificationConnections>>,
        TError,
        TData
      >
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary List the notification connections, each with whether it is sending
 */

export function useListNotificationConnectionsSuspense<
  TData = Awaited<ReturnType<typeof listNotificationConnections>>,
  TError = ErrorType<
    | ListNotificationConnections401
    | ListNotificationConnections403
    | ListNotificationConnections409
    | ListNotificationConnections500
    | ListNotificationConnections503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<
        Awaited<ReturnType<typeof listNotificationConnections>>,
        TError,
        TData
      >
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getListNotificationConnectionsSuspenseQueryOptions(options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getAddNotificationConnectionUrl = () => {
  return `/api/v1/notifications/connections`;
};

/**
 * @summary Add a notification connection
 */
export const addNotificationConnection = async (
  notificationsDraftBody: NotificationsDraftBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<NotificationsConnection> => {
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
  return apiFetch<NotificationsConnection>(getAddNotificationConnectionUrl(), {
    ...options,
    method: "POST",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(notificationsDraftBody),
  });
};

export const getAddNotificationConnectionMutationKey = () => ["addNotificationConnection"] as const;

export const getAddNotificationConnectionMutationOptions = <
  TError = ErrorType<
    | AddNotificationConnection401
    | AddNotificationConnection403
    | AddNotificationConnection409
    | AddNotificationConnection422
    | AddNotificationConnection500
    | AddNotificationConnection503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof addNotificationConnection>>,
    TError,
    AddNotificationConnectionMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof addNotificationConnection>>,
  TError,
  AddNotificationConnectionMutationVariables,
  TContext
> => {
  const mutationKey = getAddNotificationConnectionMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof addNotificationConnection>>,
    AddNotificationConnectionMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return addNotificationConnection(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type AddNotificationConnectionMutationResult = NonNullable<
  Awaited<ReturnType<typeof addNotificationConnection>>
>;
export type AddNotificationConnectionMutationBody = NotificationsDraftBody;
export type AddNotificationConnectionMutationError = ErrorType<
  | AddNotificationConnection401
  | AddNotificationConnection403
  | AddNotificationConnection409
  | AddNotificationConnection422
  | AddNotificationConnection500
  | AddNotificationConnection503
>;
export type AddNotificationConnectionMutationVariables = { data: NotificationsDraftBody };

/**
 * @summary Add a notification connection
 */
export const useAddNotificationConnection = <
  TError = ErrorType<
    | AddNotificationConnection401
    | AddNotificationConnection403
    | AddNotificationConnection409
    | AddNotificationConnection422
    | AddNotificationConnection500
    | AddNotificationConnection503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof addNotificationConnection>>,
      TError,
      AddNotificationConnectionMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof addNotificationConnection>>,
  TError,
  AddNotificationConnectionMutationVariables,
  TContext
> => {
  return useMutation(getAddNotificationConnectionMutationOptions(options), queryClient);
};
export const getTestNotificationDraftUrl = () => {
  return `/api/v1/notifications/connections/test`;
};

/**
 * @summary Send a Test message to a connection that isn't saved yet
 */
export const testNotificationDraft = async (
  notificationsDraftBody: NotificationsDraftBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<NotificationsTestPassed> => {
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
  return apiFetch<NotificationsTestPassed>(getTestNotificationDraftUrl(), {
    ...options,
    method: "POST",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(notificationsDraftBody),
  });
};

export const getTestNotificationDraftMutationKey = () => ["testNotificationDraft"] as const;

export const getTestNotificationDraftMutationOptions = <
  TError = ErrorType<
    | TestNotificationDraft401
    | TestNotificationDraft403
    | TestNotificationDraft409
    | TestNotificationDraft422
    | TestNotificationDraft500
    | TestNotificationDraft503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof testNotificationDraft>>,
    TError,
    TestNotificationDraftMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof testNotificationDraft>>,
  TError,
  TestNotificationDraftMutationVariables,
  TContext
> => {
  const mutationKey = getTestNotificationDraftMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof testNotificationDraft>>,
    TestNotificationDraftMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return testNotificationDraft(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type TestNotificationDraftMutationResult = NonNullable<
  Awaited<ReturnType<typeof testNotificationDraft>>
>;
export type TestNotificationDraftMutationBody = NotificationsDraftBody;
export type TestNotificationDraftMutationError = ErrorType<
  | TestNotificationDraft401
  | TestNotificationDraft403
  | TestNotificationDraft409
  | TestNotificationDraft422
  | TestNotificationDraft500
  | TestNotificationDraft503
>;
export type TestNotificationDraftMutationVariables = { data: NotificationsDraftBody };

/**
 * @summary Send a Test message to a connection that isn't saved yet
 */
export const useTestNotificationDraft = <
  TError = ErrorType<
    | TestNotificationDraft401
    | TestNotificationDraft403
    | TestNotificationDraft409
    | TestNotificationDraft422
    | TestNotificationDraft500
    | TestNotificationDraft503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof testNotificationDraft>>,
      TError,
      TestNotificationDraftMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof testNotificationDraft>>,
  TError,
  TestNotificationDraftMutationVariables,
  TContext
> => {
  return useMutation(getTestNotificationDraftMutationOptions(options), queryClient);
};
export const getDeleteNotificationConnectionUrl = (id: string) => {
  return `/api/v1/notifications/connections/${id}`;
};

/**
 * @summary Delete a notification connection, whose waiting messages aren't sent
 */
export const deleteNotificationConnection = async (
  id: string,
  options?: Parameters<typeof apiFetch>[1],
): Promise<void> => {
  return apiFetch<void>(getDeleteNotificationConnectionUrl(id), {
    ...options,
    method: "DELETE",
  });
};

export const getDeleteNotificationConnectionMutationKey = () =>
  ["deleteNotificationConnection"] as const;

export const getDeleteNotificationConnectionMutationOptions = <
  TError = ErrorType<
    | DeleteNotificationConnection401
    | DeleteNotificationConnection403
    | DeleteNotificationConnection404
    | DeleteNotificationConnection409
    | DeleteNotificationConnection422
    | DeleteNotificationConnection500
    | DeleteNotificationConnection503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof deleteNotificationConnection>>,
    TError,
    DeleteNotificationConnectionMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof deleteNotificationConnection>>,
  TError,
  DeleteNotificationConnectionMutationVariables,
  TContext
> => {
  const mutationKey = getDeleteNotificationConnectionMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof deleteNotificationConnection>>,
    DeleteNotificationConnectionMutationVariables
  > = (props) => {
    const { id } = props ?? {};

    return deleteNotificationConnection(id, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type DeleteNotificationConnectionMutationResult = NonNullable<
  Awaited<ReturnType<typeof deleteNotificationConnection>>
>;

export type DeleteNotificationConnectionMutationError = ErrorType<
  | DeleteNotificationConnection401
  | DeleteNotificationConnection403
  | DeleteNotificationConnection404
  | DeleteNotificationConnection409
  | DeleteNotificationConnection422
  | DeleteNotificationConnection500
  | DeleteNotificationConnection503
>;
export type DeleteNotificationConnectionMutationVariables = { id: string };

/**
 * @summary Delete a notification connection, whose waiting messages aren't sent
 */
export const useDeleteNotificationConnection = <
  TError = ErrorType<
    | DeleteNotificationConnection401
    | DeleteNotificationConnection403
    | DeleteNotificationConnection404
    | DeleteNotificationConnection409
    | DeleteNotificationConnection422
    | DeleteNotificationConnection500
    | DeleteNotificationConnection503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof deleteNotificationConnection>>,
      TError,
      DeleteNotificationConnectionMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof deleteNotificationConnection>>,
  TError,
  DeleteNotificationConnectionMutationVariables,
  TContext
> => {
  return useMutation(getDeleteNotificationConnectionMutationOptions(options), queryClient);
};
export const getGetNotificationConnectionUrl = (id: string) => {
  return `/api/v1/notifications/connections/${id}`;
};

/**
 * @summary Get a notification connection with whether it is sending
 */
export const getNotificationConnection = async (
  id: string,
  options?: Parameters<typeof apiFetch>[1],
): Promise<NotificationsConnection> => {
  return apiFetch<NotificationsConnection>(getGetNotificationConnectionUrl(id), {
    ...options,
    method: "GET",
  });
};

export const getGetNotificationConnectionQueryKey = (id: string) => {
  return [`/api/v1/notifications/connections/${id}`] as const;
};

export const getGetNotificationConnectionSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof getNotificationConnection>>,
  TError = ErrorType<
    | GetNotificationConnection401
    | GetNotificationConnection403
    | GetNotificationConnection404
    | GetNotificationConnection409
    | GetNotificationConnection422
    | GetNotificationConnection500
    | GetNotificationConnection503
  >,
>(
  id: string,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getNotificationConnection>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getGetNotificationConnectionQueryKey(id);

  const queryFn: QueryFunction<Awaited<ReturnType<typeof getNotificationConnection>>> = ({
    signal,
  }) => getNotificationConnection(id, { signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<
    Awaited<ReturnType<typeof getNotificationConnection>>,
    TError,
    TData
  > & { queryKey: DataTag<QueryKey, TData, TError> } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type GetNotificationConnectionSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof getNotificationConnection>>
>;
export type GetNotificationConnectionSuspenseQueryError = ErrorType<
  | GetNotificationConnection401
  | GetNotificationConnection403
  | GetNotificationConnection404
  | GetNotificationConnection409
  | GetNotificationConnection422
  | GetNotificationConnection500
  | GetNotificationConnection503
>;

export function useGetNotificationConnectionSuspense<
  TData = Awaited<ReturnType<typeof getNotificationConnection>>,
  TError = ErrorType<
    | GetNotificationConnection401
    | GetNotificationConnection403
    | GetNotificationConnection404
    | GetNotificationConnection409
    | GetNotificationConnection422
    | GetNotificationConnection500
    | GetNotificationConnection503
  >,
>(
  id: string,
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getNotificationConnection>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetNotificationConnectionSuspense<
  TData = Awaited<ReturnType<typeof getNotificationConnection>>,
  TError = ErrorType<
    | GetNotificationConnection401
    | GetNotificationConnection403
    | GetNotificationConnection404
    | GetNotificationConnection409
    | GetNotificationConnection422
    | GetNotificationConnection500
    | GetNotificationConnection503
  >,
>(
  id: string,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getNotificationConnection>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetNotificationConnectionSuspense<
  TData = Awaited<ReturnType<typeof getNotificationConnection>>,
  TError = ErrorType<
    | GetNotificationConnection401
    | GetNotificationConnection403
    | GetNotificationConnection404
    | GetNotificationConnection409
    | GetNotificationConnection422
    | GetNotificationConnection500
    | GetNotificationConnection503
  >,
>(
  id: string,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getNotificationConnection>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary Get a notification connection with whether it is sending
 */

export function useGetNotificationConnectionSuspense<
  TData = Awaited<ReturnType<typeof getNotificationConnection>>,
  TError = ErrorType<
    | GetNotificationConnection401
    | GetNotificationConnection403
    | GetNotificationConnection404
    | GetNotificationConnection409
    | GetNotificationConnection422
    | GetNotificationConnection500
    | GetNotificationConnection503
  >,
>(
  id: string,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getNotificationConnection>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getGetNotificationConnectionSuspenseQueryOptions(id, options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getUpdateNotificationConnectionUrl = (id: string) => {
  return `/api/v1/notifications/connections/${id}`;
};

/**
 * @summary Change a notification connection, which also sends the messages it held while paused
 */
export const updateNotificationConnection = async (
  id: string,
  notificationsEditBody: NotificationsEditBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<NotificationsConnection> => {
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
  return apiFetch<NotificationsConnection>(getUpdateNotificationConnectionUrl(id), {
    ...options,
    method: "PATCH",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(notificationsEditBody),
  });
};

export const getUpdateNotificationConnectionMutationKey = () =>
  ["updateNotificationConnection"] as const;

export const getUpdateNotificationConnectionMutationOptions = <
  TError = ErrorType<
    | UpdateNotificationConnection401
    | UpdateNotificationConnection403
    | UpdateNotificationConnection404
    | UpdateNotificationConnection409
    | UpdateNotificationConnection422
    | UpdateNotificationConnection500
    | UpdateNotificationConnection503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof updateNotificationConnection>>,
    TError,
    UpdateNotificationConnectionMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof updateNotificationConnection>>,
  TError,
  UpdateNotificationConnectionMutationVariables,
  TContext
> => {
  const mutationKey = getUpdateNotificationConnectionMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof updateNotificationConnection>>,
    UpdateNotificationConnectionMutationVariables
  > = (props) => {
    const { id, data } = props ?? {};

    return updateNotificationConnection(id, data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type UpdateNotificationConnectionMutationResult = NonNullable<
  Awaited<ReturnType<typeof updateNotificationConnection>>
>;
export type UpdateNotificationConnectionMutationBody = NotificationsEditBody;
export type UpdateNotificationConnectionMutationError = ErrorType<
  | UpdateNotificationConnection401
  | UpdateNotificationConnection403
  | UpdateNotificationConnection404
  | UpdateNotificationConnection409
  | UpdateNotificationConnection422
  | UpdateNotificationConnection500
  | UpdateNotificationConnection503
>;
export type UpdateNotificationConnectionMutationVariables = {
  id: string;
  data: NotificationsEditBody;
};

/**
 * @summary Change a notification connection, which also sends the messages it held while paused
 */
export const useUpdateNotificationConnection = <
  TError = ErrorType<
    | UpdateNotificationConnection401
    | UpdateNotificationConnection403
    | UpdateNotificationConnection404
    | UpdateNotificationConnection409
    | UpdateNotificationConnection422
    | UpdateNotificationConnection500
    | UpdateNotificationConnection503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof updateNotificationConnection>>,
      TError,
      UpdateNotificationConnectionMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof updateNotificationConnection>>,
  TError,
  UpdateNotificationConnectionMutationVariables,
  TContext
> => {
  return useMutation(getUpdateNotificationConnectionMutationOptions(options), queryClient);
};
export const getTestNotificationConnectionUrl = (id: string) => {
  return `/api/v1/notifications/connections/${id}/test`;
};

/**
 * @summary Send a Test message to a saved connection, with any unsaved edits applied. A passing Test of the saved values also sends the messages held while it was paused
 */
export const testNotificationConnection = async (
  id: string,
  notificationsEditBody: NotificationsEditBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<NotificationsTestPassed> => {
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
  return apiFetch<NotificationsTestPassed>(getTestNotificationConnectionUrl(id), {
    ...options,
    method: "POST",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(notificationsEditBody),
  });
};

export const getTestNotificationConnectionMutationKey = () =>
  ["testNotificationConnection"] as const;

export const getTestNotificationConnectionMutationOptions = <
  TError = ErrorType<
    | TestNotificationConnection401
    | TestNotificationConnection403
    | TestNotificationConnection404
    | TestNotificationConnection409
    | TestNotificationConnection422
    | TestNotificationConnection500
    | TestNotificationConnection503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof testNotificationConnection>>,
    TError,
    TestNotificationConnectionMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof testNotificationConnection>>,
  TError,
  TestNotificationConnectionMutationVariables,
  TContext
> => {
  const mutationKey = getTestNotificationConnectionMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof testNotificationConnection>>,
    TestNotificationConnectionMutationVariables
  > = (props) => {
    const { id, data } = props ?? {};

    return testNotificationConnection(id, data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type TestNotificationConnectionMutationResult = NonNullable<
  Awaited<ReturnType<typeof testNotificationConnection>>
>;
export type TestNotificationConnectionMutationBody = NotificationsEditBody;
export type TestNotificationConnectionMutationError = ErrorType<
  | TestNotificationConnection401
  | TestNotificationConnection403
  | TestNotificationConnection404
  | TestNotificationConnection409
  | TestNotificationConnection422
  | TestNotificationConnection500
  | TestNotificationConnection503
>;
export type TestNotificationConnectionMutationVariables = {
  id: string;
  data: NotificationsEditBody;
};

/**
 * @summary Send a Test message to a saved connection, with any unsaved edits applied. A passing Test of the saved values also sends the messages held while it was paused
 */
export const useTestNotificationConnection = <
  TError = ErrorType<
    | TestNotificationConnection401
    | TestNotificationConnection403
    | TestNotificationConnection404
    | TestNotificationConnection409
    | TestNotificationConnection422
    | TestNotificationConnection500
    | TestNotificationConnection503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof testNotificationConnection>>,
      TError,
      TestNotificationConnectionMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof testNotificationConnection>>,
  TError,
  TestNotificationConnectionMutationVariables,
  TContext
> => {
  return useMutation(getTestNotificationConnectionMutationOptions(options), queryClient);
};
export const getListNotificationEventsUrl = () => {
  return `/api/v1/notifications/events`;
};

/**
 * @summary List the events a connection or the bell can get
 */
export const listNotificationEvents = async (
  options?: Parameters<typeof apiFetch>[1],
): Promise<EventsOutputBody> => {
  return apiFetch<EventsOutputBody>(getListNotificationEventsUrl(), {
    ...options,
    method: "GET",
  });
};

export const getListNotificationEventsQueryKey = () => {
  return [`/api/v1/notifications/events`] as const;
};

export const getListNotificationEventsSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof listNotificationEvents>>,
  TError = ErrorType<
    | ListNotificationEvents401
    | ListNotificationEvents403
    | ListNotificationEvents409
    | ListNotificationEvents500
    | ListNotificationEvents503
  >,
>(options?: {
  query?: Partial<
    UseSuspenseQueryOptions<Awaited<ReturnType<typeof listNotificationEvents>>, TError, TData>
  >;
  request?: SecondParameter<typeof apiFetch>;
}) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getListNotificationEventsQueryKey();

  const queryFn: QueryFunction<Awaited<ReturnType<typeof listNotificationEvents>>> = ({ signal }) =>
    listNotificationEvents({ signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<
    Awaited<ReturnType<typeof listNotificationEvents>>,
    TError,
    TData
  > & { queryKey: DataTag<QueryKey, TData, TError> } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type ListNotificationEventsSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof listNotificationEvents>>
>;
export type ListNotificationEventsSuspenseQueryError = ErrorType<
  | ListNotificationEvents401
  | ListNotificationEvents403
  | ListNotificationEvents409
  | ListNotificationEvents500
  | ListNotificationEvents503
>;

export function useListNotificationEventsSuspense<
  TData = Awaited<ReturnType<typeof listNotificationEvents>>,
  TError = ErrorType<
    | ListNotificationEvents401
    | ListNotificationEvents403
    | ListNotificationEvents409
    | ListNotificationEvents500
    | ListNotificationEvents503
  >,
>(
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listNotificationEvents>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListNotificationEventsSuspense<
  TData = Awaited<ReturnType<typeof listNotificationEvents>>,
  TError = ErrorType<
    | ListNotificationEvents401
    | ListNotificationEvents403
    | ListNotificationEvents409
    | ListNotificationEvents500
    | ListNotificationEvents503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listNotificationEvents>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListNotificationEventsSuspense<
  TData = Awaited<ReturnType<typeof listNotificationEvents>>,
  TError = ErrorType<
    | ListNotificationEvents401
    | ListNotificationEvents403
    | ListNotificationEvents409
    | ListNotificationEvents500
    | ListNotificationEvents503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listNotificationEvents>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary List the events a connection or the bell can get
 */

export function useListNotificationEventsSuspense<
  TData = Awaited<ReturnType<typeof listNotificationEvents>>,
  TError = ErrorType<
    | ListNotificationEvents401
    | ListNotificationEvents403
    | ListNotificationEvents409
    | ListNotificationEvents500
    | ListNotificationEvents503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listNotificationEvents>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getListNotificationEventsSuspenseQueryOptions(options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getListNotificationsUrl = (params?: ListNotificationsParams) => {
  const normalizedParams = new URLSearchParams();

  Object.entries(params || {}).forEach(([key, value]) => {
    if (value !== undefined) {
      normalizedParams.append(key, value === null ? "null" : String(value));
    }
  });

  const stringifiedParams = normalizedParams.toString();

  return stringifiedParams.length > 0
    ? `/api/v1/notifications/feed?${stringifiedParams}`
    : `/api/v1/notifications/feed`;
};

/**
 * @summary List what the bell showed, newest first, with how many rows are unread
 */
export const listNotifications = async (
  params?: ListNotificationsParams,
  options?: Parameters<typeof apiFetch>[1],
): Promise<NotificationsFeed> => {
  return apiFetch<NotificationsFeed>(getListNotificationsUrl(params), {
    ...options,
    method: "GET",
  });
};

export const getListNotificationsQueryKey = (params?: ListNotificationsParams) => {
  return [`/api/v1/notifications/feed`, ...(params ? [params] : [])] as const;
};

export const getListNotificationsSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof listNotifications>>,
  TError = ErrorType<
    | ListNotifications401
    | ListNotifications403
    | ListNotifications409
    | ListNotifications422
    | ListNotifications500
    | ListNotifications503
  >,
>(
  params?: ListNotificationsParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listNotifications>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getListNotificationsQueryKey(params);

  const queryFn: QueryFunction<Awaited<ReturnType<typeof listNotifications>>> = ({ signal }) =>
    listNotifications(params, { signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof listNotifications>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type ListNotificationsSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof listNotifications>>
>;
export type ListNotificationsSuspenseQueryError = ErrorType<
  | ListNotifications401
  | ListNotifications403
  | ListNotifications409
  | ListNotifications422
  | ListNotifications500
  | ListNotifications503
>;

export function useListNotificationsSuspense<
  TData = Awaited<ReturnType<typeof listNotifications>>,
  TError = ErrorType<
    | ListNotifications401
    | ListNotifications403
    | ListNotifications409
    | ListNotifications422
    | ListNotifications500
    | ListNotifications503
  >,
>(
  params: undefined | ListNotificationsParams,
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listNotifications>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListNotificationsSuspense<
  TData = Awaited<ReturnType<typeof listNotifications>>,
  TError = ErrorType<
    | ListNotifications401
    | ListNotifications403
    | ListNotifications409
    | ListNotifications422
    | ListNotifications500
    | ListNotifications503
  >,
>(
  params?: ListNotificationsParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listNotifications>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListNotificationsSuspense<
  TData = Awaited<ReturnType<typeof listNotifications>>,
  TError = ErrorType<
    | ListNotifications401
    | ListNotifications403
    | ListNotifications409
    | ListNotifications422
    | ListNotifications500
    | ListNotifications503
  >,
>(
  params?: ListNotificationsParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listNotifications>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary List what the bell showed, newest first, with how many rows are unread
 */

export function useListNotificationsSuspense<
  TData = Awaited<ReturnType<typeof listNotifications>>,
  TError = ErrorType<
    | ListNotifications401
    | ListNotifications403
    | ListNotifications409
    | ListNotifications422
    | ListNotifications500
    | ListNotifications503
  >,
>(
  params?: ListNotificationsParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listNotifications>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getListNotificationsSuspenseQueryOptions(params, options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getMarkNotificationsSeenUrl = () => {
  return `/api/v1/notifications/feed/seen`;
};

/**
 * @summary Mark the bell's rows up to through as read for the signed-in Admin
 */
export const markNotificationsSeen = async (
  seenInputBody: SeenInputBody,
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
  return apiFetch<void>(getMarkNotificationsSeenUrl(), {
    ...options,
    method: "POST",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(seenInputBody),
  });
};

export const getMarkNotificationsSeenMutationKey = () => ["markNotificationsSeen"] as const;

export const getMarkNotificationsSeenMutationOptions = <
  TError = ErrorType<
    | MarkNotificationsSeen401
    | MarkNotificationsSeen403
    | MarkNotificationsSeen409
    | MarkNotificationsSeen422
    | MarkNotificationsSeen500
    | MarkNotificationsSeen503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof markNotificationsSeen>>,
    TError,
    MarkNotificationsSeenMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof markNotificationsSeen>>,
  TError,
  MarkNotificationsSeenMutationVariables,
  TContext
> => {
  const mutationKey = getMarkNotificationsSeenMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof markNotificationsSeen>>,
    MarkNotificationsSeenMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return markNotificationsSeen(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type MarkNotificationsSeenMutationResult = NonNullable<
  Awaited<ReturnType<typeof markNotificationsSeen>>
>;
export type MarkNotificationsSeenMutationBody = SeenInputBody;
export type MarkNotificationsSeenMutationError = ErrorType<
  | MarkNotificationsSeen401
  | MarkNotificationsSeen403
  | MarkNotificationsSeen409
  | MarkNotificationsSeen422
  | MarkNotificationsSeen500
  | MarkNotificationsSeen503
>;
export type MarkNotificationsSeenMutationVariables = { data: SeenInputBody };

/**
 * @summary Mark the bell's rows up to through as read for the signed-in Admin
 */
export const useMarkNotificationsSeen = <
  TError = ErrorType<
    | MarkNotificationsSeen401
    | MarkNotificationsSeen403
    | MarkNotificationsSeen409
    | MarkNotificationsSeen422
    | MarkNotificationsSeen500
    | MarkNotificationsSeen503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof markNotificationsSeen>>,
      TError,
      MarkNotificationsSeenMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof markNotificationsSeen>>,
  TError,
  MarkNotificationsSeenMutationVariables,
  TContext
> => {
  return useMutation(getMarkNotificationsSeenMutationOptions(options), queryClient);
};
export const getListNotificationProvidersUrl = () => {
  return `/api/v1/notifications/providers`;
};

/**
 * @summary List the providers a notification connection can send through, each with its fields
 */
export const listNotificationProviders = async (
  options?: Parameters<typeof apiFetch>[1],
): Promise<ProvidersOutputBody> => {
  return apiFetch<ProvidersOutputBody>(getListNotificationProvidersUrl(), {
    ...options,
    method: "GET",
  });
};

export const getListNotificationProvidersQueryKey = () => {
  return [`/api/v1/notifications/providers`] as const;
};

export const getListNotificationProvidersSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof listNotificationProviders>>,
  TError = ErrorType<
    | ListNotificationProviders401
    | ListNotificationProviders403
    | ListNotificationProviders409
    | ListNotificationProviders500
    | ListNotificationProviders503
  >,
>(options?: {
  query?: Partial<
    UseSuspenseQueryOptions<Awaited<ReturnType<typeof listNotificationProviders>>, TError, TData>
  >;
  request?: SecondParameter<typeof apiFetch>;
}) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getListNotificationProvidersQueryKey();

  const queryFn: QueryFunction<Awaited<ReturnType<typeof listNotificationProviders>>> = ({
    signal,
  }) => listNotificationProviders({ signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<
    Awaited<ReturnType<typeof listNotificationProviders>>,
    TError,
    TData
  > & { queryKey: DataTag<QueryKey, TData, TError> } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type ListNotificationProvidersSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof listNotificationProviders>>
>;
export type ListNotificationProvidersSuspenseQueryError = ErrorType<
  | ListNotificationProviders401
  | ListNotificationProviders403
  | ListNotificationProviders409
  | ListNotificationProviders500
  | ListNotificationProviders503
>;

export function useListNotificationProvidersSuspense<
  TData = Awaited<ReturnType<typeof listNotificationProviders>>,
  TError = ErrorType<
    | ListNotificationProviders401
    | ListNotificationProviders403
    | ListNotificationProviders409
    | ListNotificationProviders500
    | ListNotificationProviders503
  >,
>(
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listNotificationProviders>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListNotificationProvidersSuspense<
  TData = Awaited<ReturnType<typeof listNotificationProviders>>,
  TError = ErrorType<
    | ListNotificationProviders401
    | ListNotificationProviders403
    | ListNotificationProviders409
    | ListNotificationProviders500
    | ListNotificationProviders503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listNotificationProviders>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListNotificationProvidersSuspense<
  TData = Awaited<ReturnType<typeof listNotificationProviders>>,
  TError = ErrorType<
    | ListNotificationProviders401
    | ListNotificationProviders403
    | ListNotificationProviders409
    | ListNotificationProviders500
    | ListNotificationProviders503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listNotificationProviders>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary List the providers a notification connection can send through, each with its fields
 */

export function useListNotificationProvidersSuspense<
  TData = Awaited<ReturnType<typeof listNotificationProviders>>,
  TError = ErrorType<
    | ListNotificationProviders401
    | ListNotificationProviders403
    | ListNotificationProviders409
    | ListNotificationProviders500
    | ListNotificationProviders503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listNotificationProviders>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getListNotificationProvidersSuspenseQueryOptions(options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getGetNotificationSettingsUrl = () => {
  return `/api/v1/notifications/settings`;
};

/**
 * @summary Get the Notifications settings
 */
export const getNotificationSettings = async (
  options?: Parameters<typeof apiFetch>[1],
): Promise<SettingsOutputBody> => {
  return apiFetch<SettingsOutputBody>(getGetNotificationSettingsUrl(), {
    ...options,
    method: "GET",
  });
};

export const getGetNotificationSettingsQueryKey = () => {
  return [`/api/v1/notifications/settings`] as const;
};

export const getGetNotificationSettingsSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof getNotificationSettings>>,
  TError = ErrorType<
    | GetNotificationSettings401
    | GetNotificationSettings403
    | GetNotificationSettings409
    | GetNotificationSettings500
    | GetNotificationSettings503
  >,
>(options?: {
  query?: Partial<
    UseSuspenseQueryOptions<Awaited<ReturnType<typeof getNotificationSettings>>, TError, TData>
  >;
  request?: SecondParameter<typeof apiFetch>;
}) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getGetNotificationSettingsQueryKey();

  const queryFn: QueryFunction<Awaited<ReturnType<typeof getNotificationSettings>>> = ({
    signal,
  }) => getNotificationSettings({ signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<
    Awaited<ReturnType<typeof getNotificationSettings>>,
    TError,
    TData
  > & { queryKey: DataTag<QueryKey, TData, TError> } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type GetNotificationSettingsSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof getNotificationSettings>>
>;
export type GetNotificationSettingsSuspenseQueryError = ErrorType<
  | GetNotificationSettings401
  | GetNotificationSettings403
  | GetNotificationSettings409
  | GetNotificationSettings500
  | GetNotificationSettings503
>;

export function useGetNotificationSettingsSuspense<
  TData = Awaited<ReturnType<typeof getNotificationSettings>>,
  TError = ErrorType<
    | GetNotificationSettings401
    | GetNotificationSettings403
    | GetNotificationSettings409
    | GetNotificationSettings500
    | GetNotificationSettings503
  >,
>(
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getNotificationSettings>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetNotificationSettingsSuspense<
  TData = Awaited<ReturnType<typeof getNotificationSettings>>,
  TError = ErrorType<
    | GetNotificationSettings401
    | GetNotificationSettings403
    | GetNotificationSettings409
    | GetNotificationSettings500
    | GetNotificationSettings503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getNotificationSettings>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetNotificationSettingsSuspense<
  TData = Awaited<ReturnType<typeof getNotificationSettings>>,
  TError = ErrorType<
    | GetNotificationSettings401
    | GetNotificationSettings403
    | GetNotificationSettings409
    | GetNotificationSettings500
    | GetNotificationSettings503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getNotificationSettings>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary Get the Notifications settings
 */

export function useGetNotificationSettingsSuspense<
  TData = Awaited<ReturnType<typeof getNotificationSettings>>,
  TError = ErrorType<
    | GetNotificationSettings401
    | GetNotificationSettings403
    | GetNotificationSettings409
    | GetNotificationSettings500
    | GetNotificationSettings503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getNotificationSettings>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getGetNotificationSettingsSuspenseQueryOptions(options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getUpdateNotificationSettingsUrl = () => {
  return `/api/v1/notifications/settings`;
};

/**
 * @summary Change the Notifications settings by key, all or none
 */
export const updateNotificationSettings = async (
  settingsInputBody: SettingsInputBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<SettingsOutputBody> => {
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
  return apiFetch<SettingsOutputBody>(getUpdateNotificationSettingsUrl(), {
    ...options,
    method: "PATCH",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(settingsInputBody),
  });
};

export const getUpdateNotificationSettingsMutationKey = () =>
  ["updateNotificationSettings"] as const;

export const getUpdateNotificationSettingsMutationOptions = <
  TError = ErrorType<
    | UpdateNotificationSettings401
    | UpdateNotificationSettings403
    | UpdateNotificationSettings409
    | UpdateNotificationSettings422
    | UpdateNotificationSettings500
    | UpdateNotificationSettings503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof updateNotificationSettings>>,
    TError,
    UpdateNotificationSettingsMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof updateNotificationSettings>>,
  TError,
  UpdateNotificationSettingsMutationVariables,
  TContext
> => {
  const mutationKey = getUpdateNotificationSettingsMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof updateNotificationSettings>>,
    UpdateNotificationSettingsMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return updateNotificationSettings(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type UpdateNotificationSettingsMutationResult = NonNullable<
  Awaited<ReturnType<typeof updateNotificationSettings>>
>;
export type UpdateNotificationSettingsMutationBody = SettingsInputBody;
export type UpdateNotificationSettingsMutationError = ErrorType<
  | UpdateNotificationSettings401
  | UpdateNotificationSettings403
  | UpdateNotificationSettings409
  | UpdateNotificationSettings422
  | UpdateNotificationSettings500
  | UpdateNotificationSettings503
>;
export type UpdateNotificationSettingsMutationVariables = { data: SettingsInputBody };

/**
 * @summary Change the Notifications settings by key, all or none
 */
export const useUpdateNotificationSettings = <
  TError = ErrorType<
    | UpdateNotificationSettings401
    | UpdateNotificationSettings403
    | UpdateNotificationSettings409
    | UpdateNotificationSettings422
    | UpdateNotificationSettings500
    | UpdateNotificationSettings503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof updateNotificationSettings>>,
      TError,
      UpdateNotificationSettingsMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof updateNotificationSettings>>,
  TError,
  UpdateNotificationSettingsMutationVariables,
  TContext
> => {
  return useMutation(getUpdateNotificationSettingsMutationOptions(options), queryClient);
};
