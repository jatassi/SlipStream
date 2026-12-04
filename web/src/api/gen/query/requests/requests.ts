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
  ApproveInputBody,
  ApproveRequest401,
  ApproveRequest403,
  ApproveRequest404,
  ApproveRequest409,
  ApproveRequest422,
  ApproveRequest500,
  ApproveRequest502,
  ApproveRequest503,
  ApproveRequests401,
  ApproveRequests403,
  ApproveRequests409,
  ApproveRequests422,
  ApproveRequests500,
  ApproveRequests503,
  CancelRequest401,
  CancelRequest403,
  CancelRequest404,
  CancelRequest409,
  CancelRequest422,
  CancelRequest500,
  CancelRequest503,
  DeleteRequest401,
  DeleteRequest403,
  DeleteRequest404,
  DeleteRequest409,
  DeleteRequest422,
  DeleteRequest500,
  DeleteRequest503,
  DeleteRequests401,
  DeleteRequests403,
  DeleteRequests409,
  DeleteRequests422,
  DeleteRequests500,
  DeleteRequests503,
  DenyInputBody,
  DenyManyInputBody,
  DenyRequest401,
  DenyRequest403,
  DenyRequest404,
  DenyRequest409,
  DenyRequest422,
  DenyRequest500,
  DenyRequest503,
  DenyRequests401,
  DenyRequests403,
  DenyRequests409,
  DenyRequests422,
  DenyRequests500,
  DenyRequests503,
  EmailsInputBody,
  FollowRequest401,
  FollowRequest403,
  FollowRequest404,
  FollowRequest409,
  FollowRequest422,
  FollowRequest500,
  FollowRequest503,
  GetMemberRequests401,
  GetMemberRequests403,
  GetMemberRequests404,
  GetMemberRequests409,
  GetMemberRequests422,
  GetMemberRequests500,
  GetMemberRequests503,
  GetMemberWork401,
  GetMemberWork403,
  GetMemberWork404,
  GetMemberWork409,
  GetMemberWork422,
  GetMemberWork429,
  GetMemberWork500,
  GetMemberWork502,
  GetMemberWork503,
  GetMyRequest401,
  GetMyRequest403,
  GetMyRequest404,
  GetMyRequest409,
  GetMyRequest422,
  GetMyRequest500,
  GetMyRequest503,
  GetMyRequestsStatus401,
  GetMyRequestsStatus403,
  GetMyRequestsStatus409,
  GetMyRequestsStatus500,
  GetMyRequestsStatus503,
  GetRequest401,
  GetRequest403,
  GetRequest404,
  GetRequest409,
  GetRequest422,
  GetRequest500,
  GetRequest502,
  GetRequest503,
  GetRequestSettings401,
  GetRequestSettings403,
  GetRequestSettings409,
  GetRequestSettings500,
  GetRequestSettings503,
  ListMemberLibrary401,
  ListMemberLibrary403,
  ListMemberLibrary409,
  ListMemberLibrary422,
  ListMemberLibrary500,
  ListMemberLibrary503,
  ListMemberLibraryParams,
  ListMyRequests401,
  ListMyRequests403,
  ListMyRequests404,
  ListMyRequests409,
  ListMyRequests422,
  ListMyRequests500,
  ListMyRequests503,
  ListMyRequestsParams,
  ListRequestUsage401,
  ListRequestUsage403,
  ListRequestUsage409,
  ListRequestUsage500,
  ListRequestUsage503,
  ListRequests401,
  ListRequests403,
  ListRequests404,
  ListRequests409,
  ListRequests422,
  ListRequests500,
  ListRequests503,
  ListRequestsParams,
  MakeRequest401,
  MakeRequest403,
  MakeRequest404,
  MakeRequest409,
  MakeRequest422,
  MakeRequest429,
  MakeRequest500,
  MakeRequest502,
  MakeRequest503,
  MakeRequestInputBody,
  MemberRequestsInputBody,
  RequestsAdminPage,
  RequestsApproved,
  RequestsDetail,
  RequestsIdsBody,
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
  SearchRequestable401,
  SearchRequestable403,
  SearchRequestable409,
  SearchRequestable422,
  SearchRequestable429,
  SearchRequestable500,
  SearchRequestable502,
  SearchRequestable503,
  SearchRequestableParams,
  SetMyRequestEmails401,
  SetMyRequestEmails403,
  SetMyRequestEmails409,
  SetMyRequestEmails422,
  SetMyRequestEmails500,
  SetMyRequestEmails503,
  SettingsInputBody,
  UnfollowRequest401,
  UnfollowRequest403,
  UnfollowRequest404,
  UnfollowRequest409,
  UnfollowRequest422,
  UnfollowRequest500,
  UnfollowRequest503,
  UpdateMemberRequests401,
  UpdateMemberRequests403,
  UpdateMemberRequests404,
  UpdateMemberRequests409,
  UpdateMemberRequests422,
  UpdateMemberRequests500,
  UpdateMemberRequests503,
  UpdateRequestSettings401,
  UpdateRequestSettings403,
  UpdateRequestSettings409,
  UpdateRequestSettings422,
  UpdateRequestSettings500,
  UpdateRequestSettings503,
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

export const getListMemberLibraryUrl = (params?: ListMemberLibraryParams) => {
  const normalizedParams = new URLSearchParams();

  Object.entries(params || {}).forEach(([key, value]) => {
    if (value !== undefined) {
      normalizedParams.append(key, value === null ? "null" : String(value));
    }
  });

  const stringifiedParams = normalizedParams.toString();

  return stringifiedParams.length > 0
    ? `/api/v1/account/library?${stringifiedParams}`
    : `/api/v1/account/library`;
};

/**
 * @summary List the Works ready to watch
 */
export const listMemberLibrary = async (
  params?: ListMemberLibraryParams,
  options?: Parameters<typeof apiFetch>[1],
): Promise<RequestsLibraryPage> => {
  return apiFetch<RequestsLibraryPage>(getListMemberLibraryUrl(params), {
    ...options,
    method: "GET",
  });
};

export const getListMemberLibraryQueryKey = (params?: ListMemberLibraryParams) => {
  return [`/api/v1/account/library`, ...(params ? [params] : [])] as const;
};

export const getListMemberLibrarySuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof listMemberLibrary>>,
  TError = ErrorType<
    | ListMemberLibrary401
    | ListMemberLibrary403
    | ListMemberLibrary409
    | ListMemberLibrary422
    | ListMemberLibrary500
    | ListMemberLibrary503
  >,
>(
  params?: ListMemberLibraryParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMemberLibrary>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getListMemberLibraryQueryKey(params);

  const queryFn: QueryFunction<Awaited<ReturnType<typeof listMemberLibrary>>> = ({ signal }) =>
    listMemberLibrary(params, { signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMemberLibrary>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type ListMemberLibrarySuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof listMemberLibrary>>
>;
export type ListMemberLibrarySuspenseQueryError = ErrorType<
  | ListMemberLibrary401
  | ListMemberLibrary403
  | ListMemberLibrary409
  | ListMemberLibrary422
  | ListMemberLibrary500
  | ListMemberLibrary503
>;

export function useListMemberLibrarySuspense<
  TData = Awaited<ReturnType<typeof listMemberLibrary>>,
  TError = ErrorType<
    | ListMemberLibrary401
    | ListMemberLibrary403
    | ListMemberLibrary409
    | ListMemberLibrary422
    | ListMemberLibrary500
    | ListMemberLibrary503
  >,
>(
  params: undefined | ListMemberLibraryParams,
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMemberLibrary>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListMemberLibrarySuspense<
  TData = Awaited<ReturnType<typeof listMemberLibrary>>,
  TError = ErrorType<
    | ListMemberLibrary401
    | ListMemberLibrary403
    | ListMemberLibrary409
    | ListMemberLibrary422
    | ListMemberLibrary500
    | ListMemberLibrary503
  >,
>(
  params?: ListMemberLibraryParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMemberLibrary>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListMemberLibrarySuspense<
  TData = Awaited<ReturnType<typeof listMemberLibrary>>,
  TError = ErrorType<
    | ListMemberLibrary401
    | ListMemberLibrary403
    | ListMemberLibrary409
    | ListMemberLibrary422
    | ListMemberLibrary500
    | ListMemberLibrary503
  >,
>(
  params?: ListMemberLibraryParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMemberLibrary>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary List the Works ready to watch
 */

export function useListMemberLibrarySuspense<
  TData = Awaited<ReturnType<typeof listMemberLibrary>>,
  TError = ErrorType<
    | ListMemberLibrary401
    | ListMemberLibrary403
    | ListMemberLibrary409
    | ListMemberLibrary422
    | ListMemberLibrary500
    | ListMemberLibrary503
  >,
>(
  params?: ListMemberLibraryParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMemberLibrary>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getListMemberLibrarySuspenseQueryOptions(params, options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getListMyRequestsUrl = (params?: ListMyRequestsParams) => {
  const normalizedParams = new URLSearchParams();

  Object.entries(params || {}).forEach(([key, value]) => {
    if (value !== undefined) {
      normalizedParams.append(key, value === null ? "null" : String(value));
    }
  });

  const stringifiedParams = normalizedParams.toString();

  return stringifiedParams.length > 0
    ? `/api/v1/account/requests?${stringifiedParams}`
    : `/api/v1/account/requests`;
};

/**
 * @summary List your Requests and the ones you follow, or every Member's
 */
export const listMyRequests = async (
  params?: ListMyRequestsParams,
  options?: Parameters<typeof apiFetch>[1],
): Promise<RequestsMemberPage> => {
  return apiFetch<RequestsMemberPage>(getListMyRequestsUrl(params), {
    ...options,
    method: "GET",
  });
};

export const getListMyRequestsQueryKey = (params?: ListMyRequestsParams) => {
  return [`/api/v1/account/requests`, ...(params ? [params] : [])] as const;
};

export const getListMyRequestsSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof listMyRequests>>,
  TError = ErrorType<
    | ListMyRequests401
    | ListMyRequests403
    | ListMyRequests404
    | ListMyRequests409
    | ListMyRequests422
    | ListMyRequests500
    | ListMyRequests503
  >,
>(
  params?: ListMyRequestsParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMyRequests>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getListMyRequestsQueryKey(params);

  const queryFn: QueryFunction<Awaited<ReturnType<typeof listMyRequests>>> = ({ signal }) =>
    listMyRequests(params, { signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMyRequests>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type ListMyRequestsSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof listMyRequests>>
>;
export type ListMyRequestsSuspenseQueryError = ErrorType<
  | ListMyRequests401
  | ListMyRequests403
  | ListMyRequests404
  | ListMyRequests409
  | ListMyRequests422
  | ListMyRequests500
  | ListMyRequests503
>;

export function useListMyRequestsSuspense<
  TData = Awaited<ReturnType<typeof listMyRequests>>,
  TError = ErrorType<
    | ListMyRequests401
    | ListMyRequests403
    | ListMyRequests404
    | ListMyRequests409
    | ListMyRequests422
    | ListMyRequests500
    | ListMyRequests503
  >,
>(
  params: undefined | ListMyRequestsParams,
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMyRequests>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListMyRequestsSuspense<
  TData = Awaited<ReturnType<typeof listMyRequests>>,
  TError = ErrorType<
    | ListMyRequests401
    | ListMyRequests403
    | ListMyRequests404
    | ListMyRequests409
    | ListMyRequests422
    | ListMyRequests500
    | ListMyRequests503
  >,
>(
  params?: ListMyRequestsParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMyRequests>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListMyRequestsSuspense<
  TData = Awaited<ReturnType<typeof listMyRequests>>,
  TError = ErrorType<
    | ListMyRequests401
    | ListMyRequests403
    | ListMyRequests404
    | ListMyRequests409
    | ListMyRequests422
    | ListMyRequests500
    | ListMyRequests503
  >,
>(
  params?: ListMyRequestsParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMyRequests>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary List your Requests and the ones you follow, or every Member's
 */

export function useListMyRequestsSuspense<
  TData = Awaited<ReturnType<typeof listMyRequests>>,
  TError = ErrorType<
    | ListMyRequests401
    | ListMyRequests403
    | ListMyRequests404
    | ListMyRequests409
    | ListMyRequests422
    | ListMyRequests500
    | ListMyRequests503
  >,
>(
  params?: ListMyRequestsParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listMyRequests>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getListMyRequestsSuspenseQueryOptions(params, options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getMakeRequestUrl = () => {
  return `/api/v1/account/requests`;
};

/**
 * @summary Request a Work, or some of its levels and Items
 */
export const makeRequest = async (
  makeRequestInputBody: MakeRequestInputBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<RequestsMade> => {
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
  return apiFetch<RequestsMade>(getMakeRequestUrl(), {
    ...options,
    method: "POST",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(makeRequestInputBody),
  });
};

export const getMakeRequestMutationKey = () => ["makeRequest"] as const;

export const getMakeRequestMutationOptions = <
  TError = ErrorType<
    | MakeRequest401
    | MakeRequest403
    | MakeRequest404
    | MakeRequest409
    | MakeRequest422
    | MakeRequest429
    | MakeRequest500
    | MakeRequest502
    | MakeRequest503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof makeRequest>>,
    TError,
    MakeRequestMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof makeRequest>>,
  TError,
  MakeRequestMutationVariables,
  TContext
> => {
  const mutationKey = getMakeRequestMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof makeRequest>>,
    MakeRequestMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return makeRequest(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type MakeRequestMutationResult = NonNullable<Awaited<ReturnType<typeof makeRequest>>>;
export type MakeRequestMutationBody = MakeRequestInputBody;
export type MakeRequestMutationError = ErrorType<
  | MakeRequest401
  | MakeRequest403
  | MakeRequest404
  | MakeRequest409
  | MakeRequest422
  | MakeRequest429
  | MakeRequest500
  | MakeRequest502
  | MakeRequest503
>;
export type MakeRequestMutationVariables = { data: MakeRequestInputBody };

/**
 * @summary Request a Work, or some of its levels and Items
 */
export const useMakeRequest = <
  TError = ErrorType<
    | MakeRequest401
    | MakeRequest403
    | MakeRequest404
    | MakeRequest409
    | MakeRequest422
    | MakeRequest429
    | MakeRequest500
    | MakeRequest502
    | MakeRequest503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof makeRequest>>,
      TError,
      MakeRequestMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof makeRequest>>,
  TError,
  MakeRequestMutationVariables,
  TContext
> => {
  return useMutation(getMakeRequestMutationOptions(options), queryClient);
};
export const getSetMyRequestEmailsUrl = () => {
  return `/api/v1/account/requests/emails`;
};

/**
 * @summary Choose whether you get an email when something is ready to watch
 */
export const setMyRequestEmails = async (
  emailsInputBody: EmailsInputBody,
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
  return apiFetch<void>(getSetMyRequestEmailsUrl(), {
    ...options,
    method: "PUT",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(emailsInputBody),
  });
};

export const getSetMyRequestEmailsMutationKey = () => ["setMyRequestEmails"] as const;

export const getSetMyRequestEmailsMutationOptions = <
  TError = ErrorType<
    | SetMyRequestEmails401
    | SetMyRequestEmails403
    | SetMyRequestEmails409
    | SetMyRequestEmails422
    | SetMyRequestEmails500
    | SetMyRequestEmails503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof setMyRequestEmails>>,
    TError,
    SetMyRequestEmailsMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof setMyRequestEmails>>,
  TError,
  SetMyRequestEmailsMutationVariables,
  TContext
> => {
  const mutationKey = getSetMyRequestEmailsMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof setMyRequestEmails>>,
    SetMyRequestEmailsMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return setMyRequestEmails(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type SetMyRequestEmailsMutationResult = NonNullable<
  Awaited<ReturnType<typeof setMyRequestEmails>>
>;
export type SetMyRequestEmailsMutationBody = EmailsInputBody;
export type SetMyRequestEmailsMutationError = ErrorType<
  | SetMyRequestEmails401
  | SetMyRequestEmails403
  | SetMyRequestEmails409
  | SetMyRequestEmails422
  | SetMyRequestEmails500
  | SetMyRequestEmails503
>;
export type SetMyRequestEmailsMutationVariables = { data: EmailsInputBody };

/**
 * @summary Choose whether you get an email when something is ready to watch
 */
export const useSetMyRequestEmails = <
  TError = ErrorType<
    | SetMyRequestEmails401
    | SetMyRequestEmails403
    | SetMyRequestEmails409
    | SetMyRequestEmails422
    | SetMyRequestEmails500
    | SetMyRequestEmails503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof setMyRequestEmails>>,
      TError,
      SetMyRequestEmailsMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof setMyRequestEmails>>,
  TError,
  SetMyRequestEmailsMutationVariables,
  TContext
> => {
  return useMutation(getSetMyRequestEmailsMutationOptions(options), queryClient);
};
export const getSearchRequestableUrl = (params: SearchRequestableParams) => {
  const normalizedParams = new URLSearchParams();

  Object.entries(params || {}).forEach(([key, value]) => {
    if (value !== undefined) {
      normalizedParams.append(key, value === null ? "null" : String(value));
    }
  });

  const stringifiedParams = normalizedParams.toString();

  return stringifiedParams.length > 0
    ? `/api/v1/account/requests/search?${stringifiedParams}`
    : `/api/v1/account/requests/search`;
};

/**
 * @summary Search the catalog for something to request
 */
export const searchRequestable = async (
  params: SearchRequestableParams,
  options?: Parameters<typeof apiFetch>[1],
): Promise<RequestsSearchResults> => {
  return apiFetch<RequestsSearchResults>(getSearchRequestableUrl(params), {
    ...options,
    method: "GET",
  });
};

export const getSearchRequestableQueryKey = (params?: SearchRequestableParams) => {
  return [`/api/v1/account/requests/search`, ...(params ? [params] : [])] as const;
};

export const getSearchRequestableSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof searchRequestable>>,
  TError = ErrorType<
    | SearchRequestable401
    | SearchRequestable403
    | SearchRequestable409
    | SearchRequestable422
    | SearchRequestable429
    | SearchRequestable500
    | SearchRequestable502
    | SearchRequestable503
  >,
>(
  params: SearchRequestableParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof searchRequestable>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getSearchRequestableQueryKey(params);

  const queryFn: QueryFunction<Awaited<ReturnType<typeof searchRequestable>>> = ({ signal }) =>
    searchRequestable(params, { signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof searchRequestable>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type SearchRequestableSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof searchRequestable>>
>;
export type SearchRequestableSuspenseQueryError = ErrorType<
  | SearchRequestable401
  | SearchRequestable403
  | SearchRequestable409
  | SearchRequestable422
  | SearchRequestable429
  | SearchRequestable500
  | SearchRequestable502
  | SearchRequestable503
>;

export function useSearchRequestableSuspense<
  TData = Awaited<ReturnType<typeof searchRequestable>>,
  TError = ErrorType<
    | SearchRequestable401
    | SearchRequestable403
    | SearchRequestable409
    | SearchRequestable422
    | SearchRequestable429
    | SearchRequestable500
    | SearchRequestable502
    | SearchRequestable503
  >,
>(
  params: SearchRequestableParams,
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof searchRequestable>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useSearchRequestableSuspense<
  TData = Awaited<ReturnType<typeof searchRequestable>>,
  TError = ErrorType<
    | SearchRequestable401
    | SearchRequestable403
    | SearchRequestable409
    | SearchRequestable422
    | SearchRequestable429
    | SearchRequestable500
    | SearchRequestable502
    | SearchRequestable503
  >,
>(
  params: SearchRequestableParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof searchRequestable>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useSearchRequestableSuspense<
  TData = Awaited<ReturnType<typeof searchRequestable>>,
  TError = ErrorType<
    | SearchRequestable401
    | SearchRequestable403
    | SearchRequestable409
    | SearchRequestable422
    | SearchRequestable429
    | SearchRequestable500
    | SearchRequestable502
    | SearchRequestable503
  >,
>(
  params: SearchRequestableParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof searchRequestable>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary Search the catalog for something to request
 */

export function useSearchRequestableSuspense<
  TData = Awaited<ReturnType<typeof searchRequestable>>,
  TError = ErrorType<
    | SearchRequestable401
    | SearchRequestable403
    | SearchRequestable409
    | SearchRequestable422
    | SearchRequestable429
    | SearchRequestable500
    | SearchRequestable502
    | SearchRequestable503
  >,
>(
  params: SearchRequestableParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof searchRequestable>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getSearchRequestableSuspenseQueryOptions(params, options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getGetMyRequestsStatusUrl = () => {
  return `/api/v1/account/requests/status`;
};

/**
 * @summary Get whether you can request anything, and this week's Requests against your limit for each Content Type
 */
export const getMyRequestsStatus = async (
  options?: Parameters<typeof apiFetch>[1],
): Promise<RequestsMemberStatus> => {
  return apiFetch<RequestsMemberStatus>(getGetMyRequestsStatusUrl(), {
    ...options,
    method: "GET",
  });
};

export const getGetMyRequestsStatusQueryKey = () => {
  return [`/api/v1/account/requests/status`] as const;
};

export const getGetMyRequestsStatusSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof getMyRequestsStatus>>,
  TError = ErrorType<
    | GetMyRequestsStatus401
    | GetMyRequestsStatus403
    | GetMyRequestsStatus409
    | GetMyRequestsStatus500
    | GetMyRequestsStatus503
  >,
>(options?: {
  query?: Partial<
    UseSuspenseQueryOptions<Awaited<ReturnType<typeof getMyRequestsStatus>>, TError, TData>
  >;
  request?: SecondParameter<typeof apiFetch>;
}) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getGetMyRequestsStatusQueryKey();

  const queryFn: QueryFunction<Awaited<ReturnType<typeof getMyRequestsStatus>>> = ({ signal }) =>
    getMyRequestsStatus({ signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof getMyRequestsStatus>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type GetMyRequestsStatusSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof getMyRequestsStatus>>
>;
export type GetMyRequestsStatusSuspenseQueryError = ErrorType<
  | GetMyRequestsStatus401
  | GetMyRequestsStatus403
  | GetMyRequestsStatus409
  | GetMyRequestsStatus500
  | GetMyRequestsStatus503
>;

export function useGetMyRequestsStatusSuspense<
  TData = Awaited<ReturnType<typeof getMyRequestsStatus>>,
  TError = ErrorType<
    | GetMyRequestsStatus401
    | GetMyRequestsStatus403
    | GetMyRequestsStatus409
    | GetMyRequestsStatus500
    | GetMyRequestsStatus503
  >,
>(
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getMyRequestsStatus>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetMyRequestsStatusSuspense<
  TData = Awaited<ReturnType<typeof getMyRequestsStatus>>,
  TError = ErrorType<
    | GetMyRequestsStatus401
    | GetMyRequestsStatus403
    | GetMyRequestsStatus409
    | GetMyRequestsStatus500
    | GetMyRequestsStatus503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getMyRequestsStatus>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetMyRequestsStatusSuspense<
  TData = Awaited<ReturnType<typeof getMyRequestsStatus>>,
  TError = ErrorType<
    | GetMyRequestsStatus401
    | GetMyRequestsStatus403
    | GetMyRequestsStatus409
    | GetMyRequestsStatus500
    | GetMyRequestsStatus503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getMyRequestsStatus>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary Get whether you can request anything, and this week's Requests against your limit for each Content Type
 */

export function useGetMyRequestsStatusSuspense<
  TData = Awaited<ReturnType<typeof getMyRequestsStatus>>,
  TError = ErrorType<
    | GetMyRequestsStatus401
    | GetMyRequestsStatus403
    | GetMyRequestsStatus409
    | GetMyRequestsStatus500
    | GetMyRequestsStatus503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getMyRequestsStatus>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getGetMyRequestsStatusSuspenseQueryOptions(options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getCancelRequestUrl = (id: string) => {
  return `/api/v1/account/requests/${id}`;
};

/**
 * @summary Cancel your Pending Request. An Account that follows it takes it over
 */
export const cancelRequest = async (
  id: string,
  options?: Parameters<typeof apiFetch>[1],
): Promise<void> => {
  return apiFetch<void>(getCancelRequestUrl(id), {
    ...options,
    method: "DELETE",
  });
};

export const getCancelRequestMutationKey = () => ["cancelRequest"] as const;

export const getCancelRequestMutationOptions = <
  TError = ErrorType<
    | CancelRequest401
    | CancelRequest403
    | CancelRequest404
    | CancelRequest409
    | CancelRequest422
    | CancelRequest500
    | CancelRequest503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof cancelRequest>>,
    TError,
    CancelRequestMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof cancelRequest>>,
  TError,
  CancelRequestMutationVariables,
  TContext
> => {
  const mutationKey = getCancelRequestMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof cancelRequest>>,
    CancelRequestMutationVariables
  > = (props) => {
    const { id } = props ?? {};

    return cancelRequest(id, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type CancelRequestMutationResult = NonNullable<Awaited<ReturnType<typeof cancelRequest>>>;

export type CancelRequestMutationError = ErrorType<
  | CancelRequest401
  | CancelRequest403
  | CancelRequest404
  | CancelRequest409
  | CancelRequest422
  | CancelRequest500
  | CancelRequest503
>;
export type CancelRequestMutationVariables = { id: string };

/**
 * @summary Cancel your Pending Request. An Account that follows it takes it over
 */
export const useCancelRequest = <
  TError = ErrorType<
    | CancelRequest401
    | CancelRequest403
    | CancelRequest404
    | CancelRequest409
    | CancelRequest422
    | CancelRequest500
    | CancelRequest503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof cancelRequest>>,
      TError,
      CancelRequestMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof cancelRequest>>,
  TError,
  CancelRequestMutationVariables,
  TContext
> => {
  return useMutation(getCancelRequestMutationOptions(options), queryClient);
};
export const getGetMyRequestUrl = (id: string) => {
  return `/api/v1/account/requests/${id}`;
};

/**
 * @summary Get one Request
 */
export const getMyRequest = async (
  id: string,
  options?: Parameters<typeof apiFetch>[1],
): Promise<RequestsMemberRequest> => {
  return apiFetch<RequestsMemberRequest>(getGetMyRequestUrl(id), {
    ...options,
    method: "GET",
  });
};

export const getGetMyRequestQueryKey = (id: string) => {
  return [`/api/v1/account/requests/${id}`] as const;
};

export const getGetMyRequestSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof getMyRequest>>,
  TError = ErrorType<
    | GetMyRequest401
    | GetMyRequest403
    | GetMyRequest404
    | GetMyRequest409
    | GetMyRequest422
    | GetMyRequest500
    | GetMyRequest503
  >,
>(
  id: string,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getMyRequest>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getGetMyRequestQueryKey(id);

  const queryFn: QueryFunction<Awaited<ReturnType<typeof getMyRequest>>> = ({ signal }) =>
    getMyRequest(id, { signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof getMyRequest>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type GetMyRequestSuspenseQueryResult = NonNullable<Awaited<ReturnType<typeof getMyRequest>>>;
export type GetMyRequestSuspenseQueryError = ErrorType<
  | GetMyRequest401
  | GetMyRequest403
  | GetMyRequest404
  | GetMyRequest409
  | GetMyRequest422
  | GetMyRequest500
  | GetMyRequest503
>;

export function useGetMyRequestSuspense<
  TData = Awaited<ReturnType<typeof getMyRequest>>,
  TError = ErrorType<
    | GetMyRequest401
    | GetMyRequest403
    | GetMyRequest404
    | GetMyRequest409
    | GetMyRequest422
    | GetMyRequest500
    | GetMyRequest503
  >,
>(
  id: string,
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getMyRequest>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetMyRequestSuspense<
  TData = Awaited<ReturnType<typeof getMyRequest>>,
  TError = ErrorType<
    | GetMyRequest401
    | GetMyRequest403
    | GetMyRequest404
    | GetMyRequest409
    | GetMyRequest422
    | GetMyRequest500
    | GetMyRequest503
  >,
>(
  id: string,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getMyRequest>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetMyRequestSuspense<
  TData = Awaited<ReturnType<typeof getMyRequest>>,
  TError = ErrorType<
    | GetMyRequest401
    | GetMyRequest403
    | GetMyRequest404
    | GetMyRequest409
    | GetMyRequest422
    | GetMyRequest500
    | GetMyRequest503
  >,
>(
  id: string,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getMyRequest>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary Get one Request
 */

export function useGetMyRequestSuspense<
  TData = Awaited<ReturnType<typeof getMyRequest>>,
  TError = ErrorType<
    | GetMyRequest401
    | GetMyRequest403
    | GetMyRequest404
    | GetMyRequest409
    | GetMyRequest422
    | GetMyRequest500
    | GetMyRequest503
  >,
>(
  id: string,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getMyRequest>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getGetMyRequestSuspenseQueryOptions(id, options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getUnfollowRequestUrl = (id: string) => {
  return `/api/v1/account/requests/${id}/following`;
};

/**
 * @summary Stop following a Request
 */
export const unfollowRequest = async (
  id: string,
  options?: Parameters<typeof apiFetch>[1],
): Promise<void> => {
  return apiFetch<void>(getUnfollowRequestUrl(id), {
    ...options,
    method: "DELETE",
  });
};

export const getUnfollowRequestMutationKey = () => ["unfollowRequest"] as const;

export const getUnfollowRequestMutationOptions = <
  TError = ErrorType<
    | UnfollowRequest401
    | UnfollowRequest403
    | UnfollowRequest404
    | UnfollowRequest409
    | UnfollowRequest422
    | UnfollowRequest500
    | UnfollowRequest503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof unfollowRequest>>,
    TError,
    UnfollowRequestMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof unfollowRequest>>,
  TError,
  UnfollowRequestMutationVariables,
  TContext
> => {
  const mutationKey = getUnfollowRequestMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof unfollowRequest>>,
    UnfollowRequestMutationVariables
  > = (props) => {
    const { id } = props ?? {};

    return unfollowRequest(id, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type UnfollowRequestMutationResult = NonNullable<
  Awaited<ReturnType<typeof unfollowRequest>>
>;

export type UnfollowRequestMutationError = ErrorType<
  | UnfollowRequest401
  | UnfollowRequest403
  | UnfollowRequest404
  | UnfollowRequest409
  | UnfollowRequest422
  | UnfollowRequest500
  | UnfollowRequest503
>;
export type UnfollowRequestMutationVariables = { id: string };

/**
 * @summary Stop following a Request
 */
export const useUnfollowRequest = <
  TError = ErrorType<
    | UnfollowRequest401
    | UnfollowRequest403
    | UnfollowRequest404
    | UnfollowRequest409
    | UnfollowRequest422
    | UnfollowRequest500
    | UnfollowRequest503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof unfollowRequest>>,
      TError,
      UnfollowRequestMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof unfollowRequest>>,
  TError,
  UnfollowRequestMutationVariables,
  TContext
> => {
  return useMutation(getUnfollowRequestMutationOptions(options), queryClient);
};
export const getFollowRequestUrl = (id: string) => {
  return `/api/v1/account/requests/${id}/following`;
};

/**
 * @summary Follow another Member's Request to hear when it's ready to watch
 */
export const followRequest = async (
  id: string,
  options?: Parameters<typeof apiFetch>[1],
): Promise<void> => {
  return apiFetch<void>(getFollowRequestUrl(id), {
    ...options,
    method: "PUT",
  });
};

export const getFollowRequestMutationKey = () => ["followRequest"] as const;

export const getFollowRequestMutationOptions = <
  TError = ErrorType<
    | FollowRequest401
    | FollowRequest403
    | FollowRequest404
    | FollowRequest409
    | FollowRequest422
    | FollowRequest500
    | FollowRequest503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof followRequest>>,
    TError,
    FollowRequestMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof followRequest>>,
  TError,
  FollowRequestMutationVariables,
  TContext
> => {
  const mutationKey = getFollowRequestMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof followRequest>>,
    FollowRequestMutationVariables
  > = (props) => {
    const { id } = props ?? {};

    return followRequest(id, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type FollowRequestMutationResult = NonNullable<Awaited<ReturnType<typeof followRequest>>>;

export type FollowRequestMutationError = ErrorType<
  | FollowRequest401
  | FollowRequest403
  | FollowRequest404
  | FollowRequest409
  | FollowRequest422
  | FollowRequest500
  | FollowRequest503
>;
export type FollowRequestMutationVariables = { id: string };

/**
 * @summary Follow another Member's Request to hear when it's ready to watch
 */
export const useFollowRequest = <
  TError = ErrorType<
    | FollowRequest401
    | FollowRequest403
    | FollowRequest404
    | FollowRequest409
    | FollowRequest422
    | FollowRequest500
    | FollowRequest503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof followRequest>>,
      TError,
      FollowRequestMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof followRequest>>,
  TError,
  FollowRequestMutationVariables,
  TContext
> => {
  return useMutation(getFollowRequestMutationOptions(options), queryClient);
};
export const getGetMemberWorkUrl = (contentType: string, key: string) => {
  return `/api/v1/account/works/${contentType}/${key}`;
};

/**
 * @summary Get a Work as a Member sees it
 */
export const getMemberWork = async (
  contentType: string,
  key: string,
  options?: Parameters<typeof apiFetch>[1],
): Promise<RequestsMemberWork> => {
  return apiFetch<RequestsMemberWork>(getGetMemberWorkUrl(contentType, key), {
    ...options,
    method: "GET",
  });
};

export const getGetMemberWorkQueryKey = (contentType: string, key: string) => {
  return [`/api/v1/account/works/${contentType}/${key}`] as const;
};

export const getGetMemberWorkSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof getMemberWork>>,
  TError = ErrorType<
    | GetMemberWork401
    | GetMemberWork403
    | GetMemberWork404
    | GetMemberWork409
    | GetMemberWork422
    | GetMemberWork429
    | GetMemberWork500
    | GetMemberWork502
    | GetMemberWork503
  >,
>(
  contentType: string,
  key: string,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getMemberWork>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getGetMemberWorkQueryKey(contentType, key);

  const queryFn: QueryFunction<Awaited<ReturnType<typeof getMemberWork>>> = ({ signal }) =>
    getMemberWork(contentType, key, { signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof getMemberWork>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type GetMemberWorkSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof getMemberWork>>
>;
export type GetMemberWorkSuspenseQueryError = ErrorType<
  | GetMemberWork401
  | GetMemberWork403
  | GetMemberWork404
  | GetMemberWork409
  | GetMemberWork422
  | GetMemberWork429
  | GetMemberWork500
  | GetMemberWork502
  | GetMemberWork503
>;

export function useGetMemberWorkSuspense<
  TData = Awaited<ReturnType<typeof getMemberWork>>,
  TError = ErrorType<
    | GetMemberWork401
    | GetMemberWork403
    | GetMemberWork404
    | GetMemberWork409
    | GetMemberWork422
    | GetMemberWork429
    | GetMemberWork500
    | GetMemberWork502
    | GetMemberWork503
  >,
>(
  contentType: string,
  key: string,
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getMemberWork>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetMemberWorkSuspense<
  TData = Awaited<ReturnType<typeof getMemberWork>>,
  TError = ErrorType<
    | GetMemberWork401
    | GetMemberWork403
    | GetMemberWork404
    | GetMemberWork409
    | GetMemberWork422
    | GetMemberWork429
    | GetMemberWork500
    | GetMemberWork502
    | GetMemberWork503
  >,
>(
  contentType: string,
  key: string,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getMemberWork>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetMemberWorkSuspense<
  TData = Awaited<ReturnType<typeof getMemberWork>>,
  TError = ErrorType<
    | GetMemberWork401
    | GetMemberWork403
    | GetMemberWork404
    | GetMemberWork409
    | GetMemberWork422
    | GetMemberWork429
    | GetMemberWork500
    | GetMemberWork502
    | GetMemberWork503
  >,
>(
  contentType: string,
  key: string,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getMemberWork>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary Get a Work as a Member sees it
 */

export function useGetMemberWorkSuspense<
  TData = Awaited<ReturnType<typeof getMemberWork>>,
  TError = ErrorType<
    | GetMemberWork401
    | GetMemberWork403
    | GetMemberWork404
    | GetMemberWork409
    | GetMemberWork422
    | GetMemberWork429
    | GetMemberWork500
    | GetMemberWork502
    | GetMemberWork503
  >,
>(
  contentType: string,
  key: string,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getMemberWork>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getGetMemberWorkSuspenseQueryOptions(contentType, key, options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getGetMemberRequestsUrl = (id: string) => {
  return `/api/v1/accounts/${id}/requests`;
};

/**
 * @summary Get a Member's auto-approve and Request limits, with this week's use
 */
export const getMemberRequests = async (
  id: string,
  options?: Parameters<typeof apiFetch>[1],
): Promise<RequestsMemberRequests> => {
  return apiFetch<RequestsMemberRequests>(getGetMemberRequestsUrl(id), {
    ...options,
    method: "GET",
  });
};

export const getGetMemberRequestsQueryKey = (id: string) => {
  return [`/api/v1/accounts/${id}/requests`] as const;
};

export const getGetMemberRequestsSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof getMemberRequests>>,
  TError = ErrorType<
    | GetMemberRequests401
    | GetMemberRequests403
    | GetMemberRequests404
    | GetMemberRequests409
    | GetMemberRequests422
    | GetMemberRequests500
    | GetMemberRequests503
  >,
>(
  id: string,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getMemberRequests>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getGetMemberRequestsQueryKey(id);

  const queryFn: QueryFunction<Awaited<ReturnType<typeof getMemberRequests>>> = ({ signal }) =>
    getMemberRequests(id, { signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof getMemberRequests>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type GetMemberRequestsSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof getMemberRequests>>
>;
export type GetMemberRequestsSuspenseQueryError = ErrorType<
  | GetMemberRequests401
  | GetMemberRequests403
  | GetMemberRequests404
  | GetMemberRequests409
  | GetMemberRequests422
  | GetMemberRequests500
  | GetMemberRequests503
>;

export function useGetMemberRequestsSuspense<
  TData = Awaited<ReturnType<typeof getMemberRequests>>,
  TError = ErrorType<
    | GetMemberRequests401
    | GetMemberRequests403
    | GetMemberRequests404
    | GetMemberRequests409
    | GetMemberRequests422
    | GetMemberRequests500
    | GetMemberRequests503
  >,
>(
  id: string,
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getMemberRequests>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetMemberRequestsSuspense<
  TData = Awaited<ReturnType<typeof getMemberRequests>>,
  TError = ErrorType<
    | GetMemberRequests401
    | GetMemberRequests403
    | GetMemberRequests404
    | GetMemberRequests409
    | GetMemberRequests422
    | GetMemberRequests500
    | GetMemberRequests503
  >,
>(
  id: string,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getMemberRequests>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetMemberRequestsSuspense<
  TData = Awaited<ReturnType<typeof getMemberRequests>>,
  TError = ErrorType<
    | GetMemberRequests401
    | GetMemberRequests403
    | GetMemberRequests404
    | GetMemberRequests409
    | GetMemberRequests422
    | GetMemberRequests500
    | GetMemberRequests503
  >,
>(
  id: string,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getMemberRequests>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary Get a Member's auto-approve and Request limits, with this week's use
 */

export function useGetMemberRequestsSuspense<
  TData = Awaited<ReturnType<typeof getMemberRequests>>,
  TError = ErrorType<
    | GetMemberRequests401
    | GetMemberRequests403
    | GetMemberRequests404
    | GetMemberRequests409
    | GetMemberRequests422
    | GetMemberRequests500
    | GetMemberRequests503
  >,
>(
  id: string,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getMemberRequests>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getGetMemberRequestsSuspenseQueryOptions(id, options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getUpdateMemberRequestsUrl = (id: string) => {
  return `/api/v1/accounts/${id}/requests`;
};

/**
 * @summary Change a Member's auto-approve and Request limits
 */
export const updateMemberRequests = async (
  id: string,
  memberRequestsInputBody: MemberRequestsInputBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<RequestsMemberRequests> => {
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
  return apiFetch<RequestsMemberRequests>(getUpdateMemberRequestsUrl(id), {
    ...options,
    method: "PUT",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(memberRequestsInputBody),
  });
};

export const getUpdateMemberRequestsMutationKey = () => ["updateMemberRequests"] as const;

export const getUpdateMemberRequestsMutationOptions = <
  TError = ErrorType<
    | UpdateMemberRequests401
    | UpdateMemberRequests403
    | UpdateMemberRequests404
    | UpdateMemberRequests409
    | UpdateMemberRequests422
    | UpdateMemberRequests500
    | UpdateMemberRequests503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof updateMemberRequests>>,
    TError,
    UpdateMemberRequestsMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof updateMemberRequests>>,
  TError,
  UpdateMemberRequestsMutationVariables,
  TContext
> => {
  const mutationKey = getUpdateMemberRequestsMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof updateMemberRequests>>,
    UpdateMemberRequestsMutationVariables
  > = (props) => {
    const { id, data } = props ?? {};

    return updateMemberRequests(id, data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type UpdateMemberRequestsMutationResult = NonNullable<
  Awaited<ReturnType<typeof updateMemberRequests>>
>;
export type UpdateMemberRequestsMutationBody = MemberRequestsInputBody;
export type UpdateMemberRequestsMutationError = ErrorType<
  | UpdateMemberRequests401
  | UpdateMemberRequests403
  | UpdateMemberRequests404
  | UpdateMemberRequests409
  | UpdateMemberRequests422
  | UpdateMemberRequests500
  | UpdateMemberRequests503
>;
export type UpdateMemberRequestsMutationVariables = { id: string; data: MemberRequestsInputBody };

/**
 * @summary Change a Member's auto-approve and Request limits
 */
export const useUpdateMemberRequests = <
  TError = ErrorType<
    | UpdateMemberRequests401
    | UpdateMemberRequests403
    | UpdateMemberRequests404
    | UpdateMemberRequests409
    | UpdateMemberRequests422
    | UpdateMemberRequests500
    | UpdateMemberRequests503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof updateMemberRequests>>,
      TError,
      UpdateMemberRequestsMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof updateMemberRequests>>,
  TError,
  UpdateMemberRequestsMutationVariables,
  TContext
> => {
  return useMutation(getUpdateMemberRequestsMutationOptions(options), queryClient);
};
export const getListRequestsUrl = (params?: ListRequestsParams) => {
  const normalizedParams = new URLSearchParams();

  Object.entries(params || {}).forEach(([key, value]) => {
    if (value !== undefined) {
      normalizedParams.append(key, value === null ? "null" : String(value));
    }
  });

  const stringifiedParams = normalizedParams.toString();

  return stringifiedParams.length > 0
    ? `/api/v1/requests?${stringifiedParams}`
    : `/api/v1/requests`;
};

/**
 * @summary List one view of the Requests queue, with the count of every view
 */
export const listRequests = async (
  params?: ListRequestsParams,
  options?: Parameters<typeof apiFetch>[1],
): Promise<RequestsAdminPage> => {
  return apiFetch<RequestsAdminPage>(getListRequestsUrl(params), {
    ...options,
    method: "GET",
  });
};

export const getListRequestsQueryKey = (params?: ListRequestsParams) => {
  return [`/api/v1/requests`, ...(params ? [params] : [])] as const;
};

export const getListRequestsSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof listRequests>>,
  TError = ErrorType<
    | ListRequests401
    | ListRequests403
    | ListRequests404
    | ListRequests409
    | ListRequests422
    | ListRequests500
    | ListRequests503
  >,
>(
  params?: ListRequestsParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listRequests>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getListRequestsQueryKey(params);

  const queryFn: QueryFunction<Awaited<ReturnType<typeof listRequests>>> = ({ signal }) =>
    listRequests(params, { signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof listRequests>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type ListRequestsSuspenseQueryResult = NonNullable<Awaited<ReturnType<typeof listRequests>>>;
export type ListRequestsSuspenseQueryError = ErrorType<
  | ListRequests401
  | ListRequests403
  | ListRequests404
  | ListRequests409
  | ListRequests422
  | ListRequests500
  | ListRequests503
>;

export function useListRequestsSuspense<
  TData = Awaited<ReturnType<typeof listRequests>>,
  TError = ErrorType<
    | ListRequests401
    | ListRequests403
    | ListRequests404
    | ListRequests409
    | ListRequests422
    | ListRequests500
    | ListRequests503
  >,
>(
  params: undefined | ListRequestsParams,
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listRequests>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListRequestsSuspense<
  TData = Awaited<ReturnType<typeof listRequests>>,
  TError = ErrorType<
    | ListRequests401
    | ListRequests403
    | ListRequests404
    | ListRequests409
    | ListRequests422
    | ListRequests500
    | ListRequests503
  >,
>(
  params?: ListRequestsParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listRequests>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListRequestsSuspense<
  TData = Awaited<ReturnType<typeof listRequests>>,
  TError = ErrorType<
    | ListRequests401
    | ListRequests403
    | ListRequests404
    | ListRequests409
    | ListRequests422
    | ListRequests500
    | ListRequests503
  >,
>(
  params?: ListRequestsParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listRequests>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary List one view of the Requests queue, with the count of every view
 */

export function useListRequestsSuspense<
  TData = Awaited<ReturnType<typeof listRequests>>,
  TError = ErrorType<
    | ListRequests401
    | ListRequests403
    | ListRequests404
    | ListRequests409
    | ListRequests422
    | ListRequests500
    | ListRequests503
  >,
>(
  params?: ListRequestsParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listRequests>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getListRequestsSuspenseQueryOptions(params, options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getApproveRequestsUrl = () => {
  return `/api/v1/requests/approve`;
};

/**
 * @summary Approve up to 100 Pending Requests with every pick, answering how each went
 */
export const approveRequests = async (
  requestsIdsBody: RequestsIdsBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<RequestsOutcomes> => {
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
  return apiFetch<RequestsOutcomes>(getApproveRequestsUrl(), {
    ...options,
    method: "POST",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(requestsIdsBody),
  });
};

export const getApproveRequestsMutationKey = () => ["approveRequests"] as const;

export const getApproveRequestsMutationOptions = <
  TError = ErrorType<
    | ApproveRequests401
    | ApproveRequests403
    | ApproveRequests409
    | ApproveRequests422
    | ApproveRequests500
    | ApproveRequests503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof approveRequests>>,
    TError,
    ApproveRequestsMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof approveRequests>>,
  TError,
  ApproveRequestsMutationVariables,
  TContext
> => {
  const mutationKey = getApproveRequestsMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof approveRequests>>,
    ApproveRequestsMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return approveRequests(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type ApproveRequestsMutationResult = NonNullable<
  Awaited<ReturnType<typeof approveRequests>>
>;
export type ApproveRequestsMutationBody = RequestsIdsBody;
export type ApproveRequestsMutationError = ErrorType<
  | ApproveRequests401
  | ApproveRequests403
  | ApproveRequests409
  | ApproveRequests422
  | ApproveRequests500
  | ApproveRequests503
>;
export type ApproveRequestsMutationVariables = { data: RequestsIdsBody };

/**
 * @summary Approve up to 100 Pending Requests with every pick, answering how each went
 */
export const useApproveRequests = <
  TError = ErrorType<
    | ApproveRequests401
    | ApproveRequests403
    | ApproveRequests409
    | ApproveRequests422
    | ApproveRequests500
    | ApproveRequests503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof approveRequests>>,
      TError,
      ApproveRequestsMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof approveRequests>>,
  TError,
  ApproveRequestsMutationVariables,
  TContext
> => {
  return useMutation(getApproveRequestsMutationOptions(options), queryClient);
};
export const getDeleteRequestsUrl = () => {
  return `/api/v1/requests/delete`;
};

/**
 * @summary Delete up to 100 Requests, answering how each went
 */
export const deleteRequests = async (
  requestsIdsBody: RequestsIdsBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<RequestsOutcomes> => {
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
  return apiFetch<RequestsOutcomes>(getDeleteRequestsUrl(), {
    ...options,
    method: "POST",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(requestsIdsBody),
  });
};

export const getDeleteRequestsMutationKey = () => ["deleteRequests"] as const;

export const getDeleteRequestsMutationOptions = <
  TError = ErrorType<
    | DeleteRequests401
    | DeleteRequests403
    | DeleteRequests409
    | DeleteRequests422
    | DeleteRequests500
    | DeleteRequests503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof deleteRequests>>,
    TError,
    DeleteRequestsMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof deleteRequests>>,
  TError,
  DeleteRequestsMutationVariables,
  TContext
> => {
  const mutationKey = getDeleteRequestsMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof deleteRequests>>,
    DeleteRequestsMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return deleteRequests(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type DeleteRequestsMutationResult = NonNullable<Awaited<ReturnType<typeof deleteRequests>>>;
export type DeleteRequestsMutationBody = RequestsIdsBody;
export type DeleteRequestsMutationError = ErrorType<
  | DeleteRequests401
  | DeleteRequests403
  | DeleteRequests409
  | DeleteRequests422
  | DeleteRequests500
  | DeleteRequests503
>;
export type DeleteRequestsMutationVariables = { data: RequestsIdsBody };

/**
 * @summary Delete up to 100 Requests, answering how each went
 */
export const useDeleteRequests = <
  TError = ErrorType<
    | DeleteRequests401
    | DeleteRequests403
    | DeleteRequests409
    | DeleteRequests422
    | DeleteRequests500
    | DeleteRequests503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof deleteRequests>>,
      TError,
      DeleteRequestsMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof deleteRequests>>,
  TError,
  DeleteRequestsMutationVariables,
  TContext
> => {
  return useMutation(getDeleteRequestsMutationOptions(options), queryClient);
};
export const getDenyRequestsUrl = () => {
  return `/api/v1/requests/deny`;
};

/**
 * @summary Deny up to 100 Pending Requests with one reason, answering how each went
 */
export const denyRequests = async (
  denyManyInputBody: DenyManyInputBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<RequestsOutcomes> => {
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
  return apiFetch<RequestsOutcomes>(getDenyRequestsUrl(), {
    ...options,
    method: "POST",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(denyManyInputBody),
  });
};

export const getDenyRequestsMutationKey = () => ["denyRequests"] as const;

export const getDenyRequestsMutationOptions = <
  TError = ErrorType<
    | DenyRequests401
    | DenyRequests403
    | DenyRequests409
    | DenyRequests422
    | DenyRequests500
    | DenyRequests503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof denyRequests>>,
    TError,
    DenyRequestsMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof denyRequests>>,
  TError,
  DenyRequestsMutationVariables,
  TContext
> => {
  const mutationKey = getDenyRequestsMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof denyRequests>>,
    DenyRequestsMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return denyRequests(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type DenyRequestsMutationResult = NonNullable<Awaited<ReturnType<typeof denyRequests>>>;
export type DenyRequestsMutationBody = DenyManyInputBody;
export type DenyRequestsMutationError = ErrorType<
  | DenyRequests401
  | DenyRequests403
  | DenyRequests409
  | DenyRequests422
  | DenyRequests500
  | DenyRequests503
>;
export type DenyRequestsMutationVariables = { data: DenyManyInputBody };

/**
 * @summary Deny up to 100 Pending Requests with one reason, answering how each went
 */
export const useDenyRequests = <
  TError = ErrorType<
    | DenyRequests401
    | DenyRequests403
    | DenyRequests409
    | DenyRequests422
    | DenyRequests500
    | DenyRequests503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof denyRequests>>,
      TError,
      DenyRequestsMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof denyRequests>>,
  TError,
  DenyRequestsMutationVariables,
  TContext
> => {
  return useMutation(getDenyRequestsMutationOptions(options), queryClient);
};
export const getGetRequestSettingsUrl = () => {
  return `/api/v1/requests/settings`;
};

/**
 * @summary Get the Requests settings
 */
export const getRequestSettings = async (
  options?: Parameters<typeof apiFetch>[1],
): Promise<RequestsRequestSettings> => {
  return apiFetch<RequestsRequestSettings>(getGetRequestSettingsUrl(), {
    ...options,
    method: "GET",
  });
};

export const getGetRequestSettingsQueryKey = () => {
  return [`/api/v1/requests/settings`] as const;
};

export const getGetRequestSettingsSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof getRequestSettings>>,
  TError = ErrorType<
    | GetRequestSettings401
    | GetRequestSettings403
    | GetRequestSettings409
    | GetRequestSettings500
    | GetRequestSettings503
  >,
>(options?: {
  query?: Partial<
    UseSuspenseQueryOptions<Awaited<ReturnType<typeof getRequestSettings>>, TError, TData>
  >;
  request?: SecondParameter<typeof apiFetch>;
}) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getGetRequestSettingsQueryKey();

  const queryFn: QueryFunction<Awaited<ReturnType<typeof getRequestSettings>>> = ({ signal }) =>
    getRequestSettings({ signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof getRequestSettings>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type GetRequestSettingsSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof getRequestSettings>>
>;
export type GetRequestSettingsSuspenseQueryError = ErrorType<
  | GetRequestSettings401
  | GetRequestSettings403
  | GetRequestSettings409
  | GetRequestSettings500
  | GetRequestSettings503
>;

export function useGetRequestSettingsSuspense<
  TData = Awaited<ReturnType<typeof getRequestSettings>>,
  TError = ErrorType<
    | GetRequestSettings401
    | GetRequestSettings403
    | GetRequestSettings409
    | GetRequestSettings500
    | GetRequestSettings503
  >,
>(
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getRequestSettings>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetRequestSettingsSuspense<
  TData = Awaited<ReturnType<typeof getRequestSettings>>,
  TError = ErrorType<
    | GetRequestSettings401
    | GetRequestSettings403
    | GetRequestSettings409
    | GetRequestSettings500
    | GetRequestSettings503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getRequestSettings>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetRequestSettingsSuspense<
  TData = Awaited<ReturnType<typeof getRequestSettings>>,
  TError = ErrorType<
    | GetRequestSettings401
    | GetRequestSettings403
    | GetRequestSettings409
    | GetRequestSettings500
    | GetRequestSettings503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getRequestSettings>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary Get the Requests settings
 */

export function useGetRequestSettingsSuspense<
  TData = Awaited<ReturnType<typeof getRequestSettings>>,
  TError = ErrorType<
    | GetRequestSettings401
    | GetRequestSettings403
    | GetRequestSettings409
    | GetRequestSettings500
    | GetRequestSettings503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getRequestSettings>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getGetRequestSettingsSuspenseQueryOptions(options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getUpdateRequestSettingsUrl = () => {
  return `/api/v1/requests/settings`;
};

/**
 * @summary Change the Requests settings, all or none
 */
export const updateRequestSettings = async (
  settingsInputBody: SettingsInputBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<RequestsRequestSettings> => {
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
  return apiFetch<RequestsRequestSettings>(getUpdateRequestSettingsUrl(), {
    ...options,
    method: "PUT",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(settingsInputBody),
  });
};

export const getUpdateRequestSettingsMutationKey = () => ["updateRequestSettings"] as const;

export const getUpdateRequestSettingsMutationOptions = <
  TError = ErrorType<
    | UpdateRequestSettings401
    | UpdateRequestSettings403
    | UpdateRequestSettings409
    | UpdateRequestSettings422
    | UpdateRequestSettings500
    | UpdateRequestSettings503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof updateRequestSettings>>,
    TError,
    UpdateRequestSettingsMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof updateRequestSettings>>,
  TError,
  UpdateRequestSettingsMutationVariables,
  TContext
> => {
  const mutationKey = getUpdateRequestSettingsMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof updateRequestSettings>>,
    UpdateRequestSettingsMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return updateRequestSettings(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type UpdateRequestSettingsMutationResult = NonNullable<
  Awaited<ReturnType<typeof updateRequestSettings>>
>;
export type UpdateRequestSettingsMutationBody = SettingsInputBody;
export type UpdateRequestSettingsMutationError = ErrorType<
  | UpdateRequestSettings401
  | UpdateRequestSettings403
  | UpdateRequestSettings409
  | UpdateRequestSettings422
  | UpdateRequestSettings500
  | UpdateRequestSettings503
>;
export type UpdateRequestSettingsMutationVariables = { data: SettingsInputBody };

/**
 * @summary Change the Requests settings, all or none
 */
export const useUpdateRequestSettings = <
  TError = ErrorType<
    | UpdateRequestSettings401
    | UpdateRequestSettings403
    | UpdateRequestSettings409
    | UpdateRequestSettings422
    | UpdateRequestSettings500
    | UpdateRequestSettings503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof updateRequestSettings>>,
      TError,
      UpdateRequestSettingsMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof updateRequestSettings>>,
  TError,
  UpdateRequestSettingsMutationVariables,
  TContext
> => {
  return useMutation(getUpdateRequestSettingsMutationOptions(options), queryClient);
};
export const getListRequestUsageUrl = () => {
  return `/api/v1/requests/usage`;
};

/**
 * @summary List each Member's Requests approved automatically this week
 */
export const listRequestUsage = async (
  options?: Parameters<typeof apiFetch>[1],
): Promise<RequestsUsage> => {
  return apiFetch<RequestsUsage>(getListRequestUsageUrl(), {
    ...options,
    method: "GET",
  });
};

export const getListRequestUsageQueryKey = () => {
  return [`/api/v1/requests/usage`] as const;
};

export const getListRequestUsageSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof listRequestUsage>>,
  TError = ErrorType<
    | ListRequestUsage401
    | ListRequestUsage403
    | ListRequestUsage409
    | ListRequestUsage500
    | ListRequestUsage503
  >,
>(options?: {
  query?: Partial<
    UseSuspenseQueryOptions<Awaited<ReturnType<typeof listRequestUsage>>, TError, TData>
  >;
  request?: SecondParameter<typeof apiFetch>;
}) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getListRequestUsageQueryKey();

  const queryFn: QueryFunction<Awaited<ReturnType<typeof listRequestUsage>>> = ({ signal }) =>
    listRequestUsage({ signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof listRequestUsage>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type ListRequestUsageSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof listRequestUsage>>
>;
export type ListRequestUsageSuspenseQueryError = ErrorType<
  | ListRequestUsage401
  | ListRequestUsage403
  | ListRequestUsage409
  | ListRequestUsage500
  | ListRequestUsage503
>;

export function useListRequestUsageSuspense<
  TData = Awaited<ReturnType<typeof listRequestUsage>>,
  TError = ErrorType<
    | ListRequestUsage401
    | ListRequestUsage403
    | ListRequestUsage409
    | ListRequestUsage500
    | ListRequestUsage503
  >,
>(
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listRequestUsage>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListRequestUsageSuspense<
  TData = Awaited<ReturnType<typeof listRequestUsage>>,
  TError = ErrorType<
    | ListRequestUsage401
    | ListRequestUsage403
    | ListRequestUsage409
    | ListRequestUsage500
    | ListRequestUsage503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listRequestUsage>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListRequestUsageSuspense<
  TData = Awaited<ReturnType<typeof listRequestUsage>>,
  TError = ErrorType<
    | ListRequestUsage401
    | ListRequestUsage403
    | ListRequestUsage409
    | ListRequestUsage500
    | ListRequestUsage503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listRequestUsage>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary List each Member's Requests approved automatically this week
 */

export function useListRequestUsageSuspense<
  TData = Awaited<ReturnType<typeof listRequestUsage>>,
  TError = ErrorType<
    | ListRequestUsage401
    | ListRequestUsage403
    | ListRequestUsage409
    | ListRequestUsage500
    | ListRequestUsage503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listRequestUsage>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getListRequestUsageSuspenseQueryOptions(options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getDeleteRequestUrl = (id: string) => {
  return `/api/v1/requests/${id}`;
};

/**
 * @summary Delete a Request. The Work and its files stay
 */
export const deleteRequest = async (
  id: string,
  options?: Parameters<typeof apiFetch>[1],
): Promise<void> => {
  return apiFetch<void>(getDeleteRequestUrl(id), {
    ...options,
    method: "DELETE",
  });
};

export const getDeleteRequestMutationKey = () => ["deleteRequest"] as const;

export const getDeleteRequestMutationOptions = <
  TError = ErrorType<
    | DeleteRequest401
    | DeleteRequest403
    | DeleteRequest404
    | DeleteRequest409
    | DeleteRequest422
    | DeleteRequest500
    | DeleteRequest503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof deleteRequest>>,
    TError,
    DeleteRequestMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof deleteRequest>>,
  TError,
  DeleteRequestMutationVariables,
  TContext
> => {
  const mutationKey = getDeleteRequestMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof deleteRequest>>,
    DeleteRequestMutationVariables
  > = (props) => {
    const { id } = props ?? {};

    return deleteRequest(id, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type DeleteRequestMutationResult = NonNullable<Awaited<ReturnType<typeof deleteRequest>>>;

export type DeleteRequestMutationError = ErrorType<
  | DeleteRequest401
  | DeleteRequest403
  | DeleteRequest404
  | DeleteRequest409
  | DeleteRequest422
  | DeleteRequest500
  | DeleteRequest503
>;
export type DeleteRequestMutationVariables = { id: string };

/**
 * @summary Delete a Request. The Work and its files stay
 */
export const useDeleteRequest = <
  TError = ErrorType<
    | DeleteRequest401
    | DeleteRequest403
    | DeleteRequest404
    | DeleteRequest409
    | DeleteRequest422
    | DeleteRequest500
    | DeleteRequest503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof deleteRequest>>,
      TError,
      DeleteRequestMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof deleteRequest>>,
  TError,
  DeleteRequestMutationVariables,
  TContext
> => {
  return useMutation(getDeleteRequestMutationOptions(options), queryClient);
};
export const getGetRequestUrl = (id: string) => {
  return `/api/v1/requests/${id}`;
};

/**
 * @summary Get one Request with what approving it would do
 */
export const getRequest = async (
  id: string,
  options?: Parameters<typeof apiFetch>[1],
): Promise<RequestsDetail> => {
  return apiFetch<RequestsDetail>(getGetRequestUrl(id), {
    ...options,
    method: "GET",
  });
};

export const getGetRequestQueryKey = (id: string) => {
  return [`/api/v1/requests/${id}`] as const;
};

export const getGetRequestSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof getRequest>>,
  TError = ErrorType<
    | GetRequest401
    | GetRequest403
    | GetRequest404
    | GetRequest409
    | GetRequest422
    | GetRequest500
    | GetRequest502
    | GetRequest503
  >,
>(
  id: string,
  options?: {
    query?: Partial<UseSuspenseQueryOptions<Awaited<ReturnType<typeof getRequest>>, TError, TData>>;
    request?: SecondParameter<typeof apiFetch>;
  },
) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getGetRequestQueryKey(id);

  const queryFn: QueryFunction<Awaited<ReturnType<typeof getRequest>>> = ({ signal }) =>
    getRequest(id, { signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof getRequest>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type GetRequestSuspenseQueryResult = NonNullable<Awaited<ReturnType<typeof getRequest>>>;
export type GetRequestSuspenseQueryError = ErrorType<
  | GetRequest401
  | GetRequest403
  | GetRequest404
  | GetRequest409
  | GetRequest422
  | GetRequest500
  | GetRequest502
  | GetRequest503
>;

export function useGetRequestSuspense<
  TData = Awaited<ReturnType<typeof getRequest>>,
  TError = ErrorType<
    | GetRequest401
    | GetRequest403
    | GetRequest404
    | GetRequest409
    | GetRequest422
    | GetRequest500
    | GetRequest502
    | GetRequest503
  >,
>(
  id: string,
  options: {
    query: Partial<UseSuspenseQueryOptions<Awaited<ReturnType<typeof getRequest>>, TError, TData>>;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetRequestSuspense<
  TData = Awaited<ReturnType<typeof getRequest>>,
  TError = ErrorType<
    | GetRequest401
    | GetRequest403
    | GetRequest404
    | GetRequest409
    | GetRequest422
    | GetRequest500
    | GetRequest502
    | GetRequest503
  >,
>(
  id: string,
  options?: {
    query?: Partial<UseSuspenseQueryOptions<Awaited<ReturnType<typeof getRequest>>, TError, TData>>;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetRequestSuspense<
  TData = Awaited<ReturnType<typeof getRequest>>,
  TError = ErrorType<
    | GetRequest401
    | GetRequest403
    | GetRequest404
    | GetRequest409
    | GetRequest422
    | GetRequest500
    | GetRequest502
    | GetRequest503
  >,
>(
  id: string,
  options?: {
    query?: Partial<UseSuspenseQueryOptions<Awaited<ReturnType<typeof getRequest>>, TError, TData>>;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary Get one Request with what approving it would do
 */

export function useGetRequestSuspense<
  TData = Awaited<ReturnType<typeof getRequest>>,
  TError = ErrorType<
    | GetRequest401
    | GetRequest403
    | GetRequest404
    | GetRequest409
    | GetRequest422
    | GetRequest500
    | GetRequest502
    | GetRequest503
  >,
>(
  id: string,
  options?: {
    query?: Partial<UseSuspenseQueryOptions<Awaited<ReturnType<typeof getRequest>>, TError, TData>>;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getGetRequestSuspenseQueryOptions(id, options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getApproveRequestUrl = (id: string) => {
  return `/api/v1/requests/${id}/approve`;
};

/**
 * @summary Approve a Pending Request, or some of its picks, adding the Work when it isn't in the library
 */
export const approveRequest = async (
  id: string,
  approveInputBody: ApproveInputBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<RequestsApproved> => {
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
  return apiFetch<RequestsApproved>(getApproveRequestUrl(id), {
    ...options,
    method: "POST",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(approveInputBody),
  });
};

export const getApproveRequestMutationKey = () => ["approveRequest"] as const;

export const getApproveRequestMutationOptions = <
  TError = ErrorType<
    | ApproveRequest401
    | ApproveRequest403
    | ApproveRequest404
    | ApproveRequest409
    | ApproveRequest422
    | ApproveRequest500
    | ApproveRequest502
    | ApproveRequest503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof approveRequest>>,
    TError,
    ApproveRequestMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof approveRequest>>,
  TError,
  ApproveRequestMutationVariables,
  TContext
> => {
  const mutationKey = getApproveRequestMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof approveRequest>>,
    ApproveRequestMutationVariables
  > = (props) => {
    const { id, data } = props ?? {};

    return approveRequest(id, data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type ApproveRequestMutationResult = NonNullable<Awaited<ReturnType<typeof approveRequest>>>;
export type ApproveRequestMutationBody = ApproveInputBody;
export type ApproveRequestMutationError = ErrorType<
  | ApproveRequest401
  | ApproveRequest403
  | ApproveRequest404
  | ApproveRequest409
  | ApproveRequest422
  | ApproveRequest500
  | ApproveRequest502
  | ApproveRequest503
>;
export type ApproveRequestMutationVariables = { id: string; data: ApproveInputBody };

/**
 * @summary Approve a Pending Request, or some of its picks, adding the Work when it isn't in the library
 */
export const useApproveRequest = <
  TError = ErrorType<
    | ApproveRequest401
    | ApproveRequest403
    | ApproveRequest404
    | ApproveRequest409
    | ApproveRequest422
    | ApproveRequest500
    | ApproveRequest502
    | ApproveRequest503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof approveRequest>>,
      TError,
      ApproveRequestMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof approveRequest>>,
  TError,
  ApproveRequestMutationVariables,
  TContext
> => {
  return useMutation(getApproveRequestMutationOptions(options), queryClient);
};
export const getDenyRequestUrl = (id: string) => {
  return `/api/v1/requests/${id}/deny`;
};

/**
 * @summary Deny a Pending Request with a reason the requester reads
 */
export const denyRequest = async (
  id: string,
  denyInputBody: DenyInputBody,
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
  return apiFetch<void>(getDenyRequestUrl(id), {
    ...options,
    method: "POST",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(denyInputBody),
  });
};

export const getDenyRequestMutationKey = () => ["denyRequest"] as const;

export const getDenyRequestMutationOptions = <
  TError = ErrorType<
    | DenyRequest401
    | DenyRequest403
    | DenyRequest404
    | DenyRequest409
    | DenyRequest422
    | DenyRequest500
    | DenyRequest503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof denyRequest>>,
    TError,
    DenyRequestMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof denyRequest>>,
  TError,
  DenyRequestMutationVariables,
  TContext
> => {
  const mutationKey = getDenyRequestMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof denyRequest>>,
    DenyRequestMutationVariables
  > = (props) => {
    const { id, data } = props ?? {};

    return denyRequest(id, data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type DenyRequestMutationResult = NonNullable<Awaited<ReturnType<typeof denyRequest>>>;
export type DenyRequestMutationBody = DenyInputBody;
export type DenyRequestMutationError = ErrorType<
  | DenyRequest401
  | DenyRequest403
  | DenyRequest404
  | DenyRequest409
  | DenyRequest422
  | DenyRequest500
  | DenyRequest503
>;
export type DenyRequestMutationVariables = { id: string; data: DenyInputBody };

/**
 * @summary Deny a Pending Request with a reason the requester reads
 */
export const useDenyRequest = <
  TError = ErrorType<
    | DenyRequest401
    | DenyRequest403
    | DenyRequest404
    | DenyRequest409
    | DenyRequest422
    | DenyRequest500
    | DenyRequest503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof denyRequest>>,
      TError,
      DenyRequestMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof denyRequest>>,
  TError,
  DenyRequestMutationVariables,
  TContext
> => {
  return useMutation(getDenyRequestMutationOptions(options), queryClient);
};
