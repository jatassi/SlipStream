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
  AddTargetInputBody,
  AddTrashTarget401,
  AddTrashTarget403,
  AddTrashTarget409,
  AddTrashTarget422,
  AddTrashTarget500,
  AddTrashTarget503,
  AddTrashTargetParams,
  CheckTrashGuides401,
  CheckTrashGuides403,
  CheckTrashGuides409,
  CheckTrashGuides500,
  CheckTrashGuides503,
  ChooseInputBody,
  ChooseTrashReviews401,
  ChooseTrashReviews403,
  ChooseTrashReviews404,
  ChooseTrashReviews409,
  ChooseTrashReviews422,
  ChooseTrashReviews500,
  ChooseTrashReviews503,
  ChooseTrashReviewsParams,
  FileNamesInputBody,
  FirstRunInputBody,
  GetTrashGuides401,
  GetTrashGuides403,
  GetTrashGuides409,
  GetTrashGuides500,
  GetTrashGuides503,
  ListTrashQualityProfiles401,
  ListTrashQualityProfiles403,
  ListTrashQualityProfiles409,
  ListTrashQualityProfiles422,
  ListTrashQualityProfiles500,
  ListTrashQualityProfiles503,
  ListTrashQualityProfilesParams,
  ListTrashReviews401,
  ListTrashReviews403,
  ListTrashReviews409,
  ListTrashReviews500,
  ListTrashReviews503,
  ListTrashTracking401,
  ListTrashTracking403,
  ListTrashTracking409,
  ListTrashTracking422,
  ListTrashTracking500,
  ListTrashTracking503,
  ListTrashTrackingParams,
  SaveTrashFirstRun401,
  SaveTrashFirstRun403,
  SaveTrashFirstRun409,
  SaveTrashFirstRun422,
  SaveTrashFirstRun500,
  SaveTrashFirstRun503,
  SaveTrashFirstRunParams,
  SetTrashFileNames401,
  SetTrashFileNames403,
  SetTrashFileNames409,
  SetTrashFileNames422,
  SetTrashFileNames500,
  SetTrashFileNames503,
  SetTrashFileNamesParams,
  SettingsInputBody,
  StopTrashTracking401,
  StopTrashTracking403,
  StopTrashTracking404,
  StopTrashTracking409,
  StopTrashTracking422,
  StopTrashTracking500,
  StopTrashTracking503,
  TrashCheckStarted,
  TrashChosen,
  TrashFileNamesSet,
  TrashFirstRunSaved,
  TrashQualityProfiles,
  TrashReviewList,
  TrashStatus,
  TrashTargetAdded,
  TrashTrackingList,
  UpdateTrashSettings401,
  UpdateTrashSettings403,
  UpdateTrashSettings409,
  UpdateTrashSettings422,
  UpdateTrashSettings500,
  UpdateTrashSettings503,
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

export const getGetTrashGuidesUrl = () => {
  return `/api/v1/trash-guides`;
};

/**
 * @summary Read where the library stands against TRaSH Guides: the snapshot it follows, the latest check, what it tracks, what waits for the Admin and the section's settings
 */
export const getTrashGuides = async (
  options?: Parameters<typeof apiFetch>[1],
): Promise<TrashStatus> => {
  return apiFetch<TrashStatus>(getGetTrashGuidesUrl(), {
    ...options,
    method: "GET",
  });
};

export const getGetTrashGuidesQueryKey = () => {
  return [`/api/v1/trash-guides`] as const;
};

export const getGetTrashGuidesSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof getTrashGuides>>,
  TError = ErrorType<
    | GetTrashGuides401
    | GetTrashGuides403
    | GetTrashGuides409
    | GetTrashGuides500
    | GetTrashGuides503
  >,
>(options?: {
  query?: Partial<
    UseSuspenseQueryOptions<Awaited<ReturnType<typeof getTrashGuides>>, TError, TData>
  >;
  request?: SecondParameter<typeof apiFetch>;
}) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getGetTrashGuidesQueryKey();

  const queryFn: QueryFunction<Awaited<ReturnType<typeof getTrashGuides>>> = ({ signal }) =>
    getTrashGuides({ signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof getTrashGuides>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type GetTrashGuidesSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof getTrashGuides>>
>;
export type GetTrashGuidesSuspenseQueryError = ErrorType<
  GetTrashGuides401 | GetTrashGuides403 | GetTrashGuides409 | GetTrashGuides500 | GetTrashGuides503
>;

export function useGetTrashGuidesSuspense<
  TData = Awaited<ReturnType<typeof getTrashGuides>>,
  TError = ErrorType<
    | GetTrashGuides401
    | GetTrashGuides403
    | GetTrashGuides409
    | GetTrashGuides500
    | GetTrashGuides503
  >,
>(
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getTrashGuides>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetTrashGuidesSuspense<
  TData = Awaited<ReturnType<typeof getTrashGuides>>,
  TError = ErrorType<
    | GetTrashGuides401
    | GetTrashGuides403
    | GetTrashGuides409
    | GetTrashGuides500
    | GetTrashGuides503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getTrashGuides>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetTrashGuidesSuspense<
  TData = Awaited<ReturnType<typeof getTrashGuides>>,
  TError = ErrorType<
    | GetTrashGuides401
    | GetTrashGuides403
    | GetTrashGuides409
    | GetTrashGuides500
    | GetTrashGuides503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getTrashGuides>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary Read where the library stands against TRaSH Guides: the snapshot it follows, the latest check, what it tracks, what waits for the Admin and the section's settings
 */

export function useGetTrashGuidesSuspense<
  TData = Awaited<ReturnType<typeof getTrashGuides>>,
  TError = ErrorType<
    | GetTrashGuides401
    | GetTrashGuides403
    | GetTrashGuides409
    | GetTrashGuides500
    | GetTrashGuides503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getTrashGuides>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getGetTrashGuidesSuspenseQueryOptions(options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getCheckTrashGuidesUrl = () => {
  return `/api/v1/trash-guides/check`;
};

/**
 * @summary Run the TRaSH Guides check now
 */
export const checkTrashGuides = async (
  options?: Parameters<typeof apiFetch>[1],
): Promise<TrashCheckStarted> => {
  return apiFetch<TrashCheckStarted>(getCheckTrashGuidesUrl(), {
    ...options,
    method: "POST",
  });
};

export const getCheckTrashGuidesMutationKey = () => ["checkTrashGuides"] as const;

export const getCheckTrashGuidesMutationOptions = <
  TError = ErrorType<
    | CheckTrashGuides401
    | CheckTrashGuides403
    | CheckTrashGuides409
    | CheckTrashGuides500
    | CheckTrashGuides503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof checkTrashGuides>>,
    TError,
    void,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<Awaited<ReturnType<typeof checkTrashGuides>>, TError, void, TContext> => {
  const mutationKey = getCheckTrashGuidesMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<Awaited<ReturnType<typeof checkTrashGuides>>, void> = () => {
    return checkTrashGuides(requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type CheckTrashGuidesMutationResult = NonNullable<
  Awaited<ReturnType<typeof checkTrashGuides>>
>;

export type CheckTrashGuidesMutationError = ErrorType<
  | CheckTrashGuides401
  | CheckTrashGuides403
  | CheckTrashGuides409
  | CheckTrashGuides500
  | CheckTrashGuides503
>;

/**
 * @summary Run the TRaSH Guides check now
 */
export const useCheckTrashGuides = <
  TError = ErrorType<
    | CheckTrashGuides401
    | CheckTrashGuides403
    | CheckTrashGuides409
    | CheckTrashGuides500
    | CheckTrashGuides503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof checkTrashGuides>>,
      TError,
      void,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<Awaited<ReturnType<typeof checkTrashGuides>>, TError, void, TContext> => {
  return useMutation(getCheckTrashGuidesMutationOptions(options), queryClient);
};
export const getSetTrashFileNamesUrl = (params?: SetTrashFileNamesParams) => {
  const normalizedParams = new URLSearchParams();

  Object.entries(params || {}).forEach(([key, value]) => {
    if (value !== undefined) {
      normalizedParams.append(key, value === null ? "null" : String(value));
    }
  });

  const stringifiedParams = normalizedParams.toString();

  return stringifiedParams.length > 0
    ? `/api/v1/trash-guides/file-names?${stringifiedParams}`
    : `/api/v1/trash-guides/file-names`;
};

/**
 * @summary Set a Content Type's folder and file templates to TRaSH Guides' and follow them
 */
export const setTrashFileNames = async (
  fileNamesInputBody: FileNamesInputBody,
  params?: SetTrashFileNamesParams,
  options?: Parameters<typeof apiFetch>[1],
): Promise<TrashFileNamesSet> => {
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
  return apiFetch<TrashFileNamesSet>(getSetTrashFileNamesUrl(params), {
    ...options,
    method: "POST",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(fileNamesInputBody),
  });
};

export const getSetTrashFileNamesMutationKey = () => ["setTrashFileNames"] as const;

export const getSetTrashFileNamesMutationOptions = <
  TError = ErrorType<
    | SetTrashFileNames401
    | SetTrashFileNames403
    | SetTrashFileNames409
    | SetTrashFileNames422
    | SetTrashFileNames500
    | SetTrashFileNames503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof setTrashFileNames>>,
    TError,
    SetTrashFileNamesMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof setTrashFileNames>>,
  TError,
  SetTrashFileNamesMutationVariables,
  TContext
> => {
  const mutationKey = getSetTrashFileNamesMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof setTrashFileNames>>,
    SetTrashFileNamesMutationVariables
  > = (props) => {
    const { data, params } = props ?? {};

    return setTrashFileNames(data, params, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type SetTrashFileNamesMutationResult = NonNullable<
  Awaited<ReturnType<typeof setTrashFileNames>>
>;
export type SetTrashFileNamesMutationBody = FileNamesInputBody;
export type SetTrashFileNamesMutationError = ErrorType<
  | SetTrashFileNames401
  | SetTrashFileNames403
  | SetTrashFileNames409
  | SetTrashFileNames422
  | SetTrashFileNames500
  | SetTrashFileNames503
>;
export type SetTrashFileNamesMutationVariables = {
  data: FileNamesInputBody;
  params?: SetTrashFileNamesParams;
};

/**
 * @summary Set a Content Type's folder and file templates to TRaSH Guides' and follow them
 */
export const useSetTrashFileNames = <
  TError = ErrorType<
    | SetTrashFileNames401
    | SetTrashFileNames403
    | SetTrashFileNames409
    | SetTrashFileNames422
    | SetTrashFileNames500
    | SetTrashFileNames503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof setTrashFileNames>>,
      TError,
      SetTrashFileNamesMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof setTrashFileNames>>,
  TError,
  SetTrashFileNamesMutationVariables,
  TContext
> => {
  return useMutation(getSetTrashFileNamesMutationOptions(options), queryClient);
};
export const getSaveTrashFirstRunUrl = (params?: SaveTrashFirstRunParams) => {
  const normalizedParams = new URLSearchParams();

  Object.entries(params || {}).forEach(([key, value]) => {
    if (value !== undefined) {
      normalizedParams.append(key, value === null ? "null" : String(value));
    }
  });

  const stringifiedParams = normalizedParams.toString();

  return stringifiedParams.length > 0
    ? `/api/v1/trash-guides/first-run?${stringifiedParams}`
    : `/api/v1/trash-guides/first-run`;
};

/**
 * @summary Save first-run setup's TRaSH Guides step: replace the starter Target in each row's default Profile and set the file names, as one save
 */
export const saveTrashFirstRun = async (
  firstRunInputBody: FirstRunInputBody,
  params?: SaveTrashFirstRunParams,
  options?: Parameters<typeof apiFetch>[1],
): Promise<TrashFirstRunSaved> => {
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
  return apiFetch<TrashFirstRunSaved>(getSaveTrashFirstRunUrl(params), {
    ...options,
    method: "POST",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(firstRunInputBody),
  });
};

export const getSaveTrashFirstRunMutationKey = () => ["saveTrashFirstRun"] as const;

export const getSaveTrashFirstRunMutationOptions = <
  TError = ErrorType<
    | SaveTrashFirstRun401
    | SaveTrashFirstRun403
    | SaveTrashFirstRun409
    | SaveTrashFirstRun422
    | SaveTrashFirstRun500
    | SaveTrashFirstRun503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof saveTrashFirstRun>>,
    TError,
    SaveTrashFirstRunMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof saveTrashFirstRun>>,
  TError,
  SaveTrashFirstRunMutationVariables,
  TContext
> => {
  const mutationKey = getSaveTrashFirstRunMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof saveTrashFirstRun>>,
    SaveTrashFirstRunMutationVariables
  > = (props) => {
    const { data, params } = props ?? {};

    return saveTrashFirstRun(data, params, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type SaveTrashFirstRunMutationResult = NonNullable<
  Awaited<ReturnType<typeof saveTrashFirstRun>>
>;
export type SaveTrashFirstRunMutationBody = FirstRunInputBody;
export type SaveTrashFirstRunMutationError = ErrorType<
  | SaveTrashFirstRun401
  | SaveTrashFirstRun403
  | SaveTrashFirstRun409
  | SaveTrashFirstRun422
  | SaveTrashFirstRun500
  | SaveTrashFirstRun503
>;
export type SaveTrashFirstRunMutationVariables = {
  data: FirstRunInputBody;
  params?: SaveTrashFirstRunParams;
};

/**
 * @summary Save first-run setup's TRaSH Guides step: replace the starter Target in each row's default Profile and set the file names, as one save
 */
export const useSaveTrashFirstRun = <
  TError = ErrorType<
    | SaveTrashFirstRun401
    | SaveTrashFirstRun403
    | SaveTrashFirstRun409
    | SaveTrashFirstRun422
    | SaveTrashFirstRun500
    | SaveTrashFirstRun503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof saveTrashFirstRun>>,
      TError,
      SaveTrashFirstRunMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof saveTrashFirstRun>>,
  TError,
  SaveTrashFirstRunMutationVariables,
  TContext
> => {
  return useMutation(getSaveTrashFirstRunMutationOptions(options), queryClient);
};
export const getListTrashQualityProfilesUrl = (params: ListTrashQualityProfilesParams) => {
  const normalizedParams = new URLSearchParams();

  Object.entries(params || {}).forEach(([key, value]) => {
    if (value !== undefined) {
      normalizedParams.append(key, value === null ? "null" : String(value));
    }
  });

  const stringifiedParams = normalizedParams.toString();

  return stringifiedParams.length > 0
    ? `/api/v1/trash-guides/quality-profiles?${stringifiedParams}`
    : `/api/v1/trash-guides/quality-profiles`;
};

/**
 * @summary List the quality profiles TRaSH Guides offers for an app, each as the Target it adds
 */
export const listTrashQualityProfiles = async (
  params: ListTrashQualityProfilesParams,
  options?: Parameters<typeof apiFetch>[1],
): Promise<TrashQualityProfiles> => {
  return apiFetch<TrashQualityProfiles>(getListTrashQualityProfilesUrl(params), {
    ...options,
    method: "GET",
  });
};

export const getListTrashQualityProfilesQueryKey = (params?: ListTrashQualityProfilesParams) => {
  return [`/api/v1/trash-guides/quality-profiles`, ...(params ? [params] : [])] as const;
};

export const getListTrashQualityProfilesSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof listTrashQualityProfiles>>,
  TError = ErrorType<
    | ListTrashQualityProfiles401
    | ListTrashQualityProfiles403
    | ListTrashQualityProfiles409
    | ListTrashQualityProfiles422
    | ListTrashQualityProfiles500
    | ListTrashQualityProfiles503
  >,
>(
  params: ListTrashQualityProfilesParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listTrashQualityProfiles>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getListTrashQualityProfilesQueryKey(params);

  const queryFn: QueryFunction<Awaited<ReturnType<typeof listTrashQualityProfiles>>> = ({
    signal,
  }) => listTrashQualityProfiles(params, { signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<
    Awaited<ReturnType<typeof listTrashQualityProfiles>>,
    TError,
    TData
  > & { queryKey: DataTag<QueryKey, TData, TError> } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type ListTrashQualityProfilesSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof listTrashQualityProfiles>>
>;
export type ListTrashQualityProfilesSuspenseQueryError = ErrorType<
  | ListTrashQualityProfiles401
  | ListTrashQualityProfiles403
  | ListTrashQualityProfiles409
  | ListTrashQualityProfiles422
  | ListTrashQualityProfiles500
  | ListTrashQualityProfiles503
>;

export function useListTrashQualityProfilesSuspense<
  TData = Awaited<ReturnType<typeof listTrashQualityProfiles>>,
  TError = ErrorType<
    | ListTrashQualityProfiles401
    | ListTrashQualityProfiles403
    | ListTrashQualityProfiles409
    | ListTrashQualityProfiles422
    | ListTrashQualityProfiles500
    | ListTrashQualityProfiles503
  >,
>(
  params: ListTrashQualityProfilesParams,
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listTrashQualityProfiles>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListTrashQualityProfilesSuspense<
  TData = Awaited<ReturnType<typeof listTrashQualityProfiles>>,
  TError = ErrorType<
    | ListTrashQualityProfiles401
    | ListTrashQualityProfiles403
    | ListTrashQualityProfiles409
    | ListTrashQualityProfiles422
    | ListTrashQualityProfiles500
    | ListTrashQualityProfiles503
  >,
>(
  params: ListTrashQualityProfilesParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listTrashQualityProfiles>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListTrashQualityProfilesSuspense<
  TData = Awaited<ReturnType<typeof listTrashQualityProfiles>>,
  TError = ErrorType<
    | ListTrashQualityProfiles401
    | ListTrashQualityProfiles403
    | ListTrashQualityProfiles409
    | ListTrashQualityProfiles422
    | ListTrashQualityProfiles500
    | ListTrashQualityProfiles503
  >,
>(
  params: ListTrashQualityProfilesParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listTrashQualityProfiles>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary List the quality profiles TRaSH Guides offers for an app, each as the Target it adds
 */

export function useListTrashQualityProfilesSuspense<
  TData = Awaited<ReturnType<typeof listTrashQualityProfiles>>,
  TError = ErrorType<
    | ListTrashQualityProfiles401
    | ListTrashQualityProfiles403
    | ListTrashQualityProfiles409
    | ListTrashQualityProfiles422
    | ListTrashQualityProfiles500
    | ListTrashQualityProfiles503
  >,
>(
  params: ListTrashQualityProfilesParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listTrashQualityProfiles>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getListTrashQualityProfilesSuspenseQueryOptions(params, options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getListTrashReviewsUrl = () => {
  return `/api/v1/trash-guides/reviews`;
};

/**
 * @summary List each tracked thing with changes from TRaSH Guides waiting for the Admin
 */
export const listTrashReviews = async (
  options?: Parameters<typeof apiFetch>[1],
): Promise<TrashReviewList> => {
  return apiFetch<TrashReviewList>(getListTrashReviewsUrl(), {
    ...options,
    method: "GET",
  });
};

export const getListTrashReviewsQueryKey = () => {
  return [`/api/v1/trash-guides/reviews`] as const;
};

export const getListTrashReviewsSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof listTrashReviews>>,
  TError = ErrorType<
    | ListTrashReviews401
    | ListTrashReviews403
    | ListTrashReviews409
    | ListTrashReviews500
    | ListTrashReviews503
  >,
>(options?: {
  query?: Partial<
    UseSuspenseQueryOptions<Awaited<ReturnType<typeof listTrashReviews>>, TError, TData>
  >;
  request?: SecondParameter<typeof apiFetch>;
}) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getListTrashReviewsQueryKey();

  const queryFn: QueryFunction<Awaited<ReturnType<typeof listTrashReviews>>> = ({ signal }) =>
    listTrashReviews({ signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof listTrashReviews>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type ListTrashReviewsSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof listTrashReviews>>
>;
export type ListTrashReviewsSuspenseQueryError = ErrorType<
  | ListTrashReviews401
  | ListTrashReviews403
  | ListTrashReviews409
  | ListTrashReviews500
  | ListTrashReviews503
>;

export function useListTrashReviewsSuspense<
  TData = Awaited<ReturnType<typeof listTrashReviews>>,
  TError = ErrorType<
    | ListTrashReviews401
    | ListTrashReviews403
    | ListTrashReviews409
    | ListTrashReviews500
    | ListTrashReviews503
  >,
>(
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listTrashReviews>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListTrashReviewsSuspense<
  TData = Awaited<ReturnType<typeof listTrashReviews>>,
  TError = ErrorType<
    | ListTrashReviews401
    | ListTrashReviews403
    | ListTrashReviews409
    | ListTrashReviews500
    | ListTrashReviews503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listTrashReviews>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListTrashReviewsSuspense<
  TData = Awaited<ReturnType<typeof listTrashReviews>>,
  TError = ErrorType<
    | ListTrashReviews401
    | ListTrashReviews403
    | ListTrashReviews409
    | ListTrashReviews500
    | ListTrashReviews503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listTrashReviews>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary List each tracked thing with changes from TRaSH Guides waiting for the Admin
 */

export function useListTrashReviewsSuspense<
  TData = Awaited<ReturnType<typeof listTrashReviews>>,
  TError = ErrorType<
    | ListTrashReviews401
    | ListTrashReviews403
    | ListTrashReviews409
    | ListTrashReviews500
    | ListTrashReviews503
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listTrashReviews>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getListTrashReviewsSuspenseQueryOptions(options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getChooseTrashReviewsUrl = (params?: ChooseTrashReviewsParams) => {
  const normalizedParams = new URLSearchParams();

  Object.entries(params || {}).forEach(([key, value]) => {
    if (value !== undefined) {
      normalizedParams.append(key, value === null ? "null" : String(value));
    }
  });

  const stringifiedParams = normalizedParams.toString();

  return stringifiedParams.length > 0
    ? `/api/v1/trash-guides/reviews?${stringifiedParams}`
    : `/api/v1/trash-guides/reviews`;
};

/**
 * @summary Save the Admin's choices for waiting changes and tracked things as one save
 */
export const chooseTrashReviews = async (
  chooseInputBody: ChooseInputBody,
  params?: ChooseTrashReviewsParams,
  options?: Parameters<typeof apiFetch>[1],
): Promise<TrashChosen> => {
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
  return apiFetch<TrashChosen>(getChooseTrashReviewsUrl(params), {
    ...options,
    method: "POST",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(chooseInputBody),
  });
};

export const getChooseTrashReviewsMutationKey = () => ["chooseTrashReviews"] as const;

export const getChooseTrashReviewsMutationOptions = <
  TError = ErrorType<
    | ChooseTrashReviews401
    | ChooseTrashReviews403
    | ChooseTrashReviews404
    | ChooseTrashReviews409
    | ChooseTrashReviews422
    | ChooseTrashReviews500
    | ChooseTrashReviews503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof chooseTrashReviews>>,
    TError,
    ChooseTrashReviewsMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof chooseTrashReviews>>,
  TError,
  ChooseTrashReviewsMutationVariables,
  TContext
> => {
  const mutationKey = getChooseTrashReviewsMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof chooseTrashReviews>>,
    ChooseTrashReviewsMutationVariables
  > = (props) => {
    const { data, params } = props ?? {};

    return chooseTrashReviews(data, params, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type ChooseTrashReviewsMutationResult = NonNullable<
  Awaited<ReturnType<typeof chooseTrashReviews>>
>;
export type ChooseTrashReviewsMutationBody = ChooseInputBody;
export type ChooseTrashReviewsMutationError = ErrorType<
  | ChooseTrashReviews401
  | ChooseTrashReviews403
  | ChooseTrashReviews404
  | ChooseTrashReviews409
  | ChooseTrashReviews422
  | ChooseTrashReviews500
  | ChooseTrashReviews503
>;
export type ChooseTrashReviewsMutationVariables = {
  data: ChooseInputBody;
  params?: ChooseTrashReviewsParams;
};

/**
 * @summary Save the Admin's choices for waiting changes and tracked things as one save
 */
export const useChooseTrashReviews = <
  TError = ErrorType<
    | ChooseTrashReviews401
    | ChooseTrashReviews403
    | ChooseTrashReviews404
    | ChooseTrashReviews409
    | ChooseTrashReviews422
    | ChooseTrashReviews500
    | ChooseTrashReviews503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof chooseTrashReviews>>,
      TError,
      ChooseTrashReviewsMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof chooseTrashReviews>>,
  TError,
  ChooseTrashReviewsMutationVariables,
  TContext
> => {
  return useMutation(getChooseTrashReviewsMutationOptions(options), queryClient);
};
export const getUpdateTrashSettingsUrl = () => {
  return `/api/v1/trash-guides/settings`;
};

/**
 * @summary Change the TRaSH Guides settings by key, all or none
 */
export const updateTrashSettings = async (
  settingsInputBody: SettingsInputBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<TrashStatus> => {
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
  return apiFetch<TrashStatus>(getUpdateTrashSettingsUrl(), {
    ...options,
    method: "PATCH",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(settingsInputBody),
  });
};

export const getUpdateTrashSettingsMutationKey = () => ["updateTrashSettings"] as const;

export const getUpdateTrashSettingsMutationOptions = <
  TError = ErrorType<
    | UpdateTrashSettings401
    | UpdateTrashSettings403
    | UpdateTrashSettings409
    | UpdateTrashSettings422
    | UpdateTrashSettings500
    | UpdateTrashSettings503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof updateTrashSettings>>,
    TError,
    UpdateTrashSettingsMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof updateTrashSettings>>,
  TError,
  UpdateTrashSettingsMutationVariables,
  TContext
> => {
  const mutationKey = getUpdateTrashSettingsMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof updateTrashSettings>>,
    UpdateTrashSettingsMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return updateTrashSettings(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type UpdateTrashSettingsMutationResult = NonNullable<
  Awaited<ReturnType<typeof updateTrashSettings>>
>;
export type UpdateTrashSettingsMutationBody = SettingsInputBody;
export type UpdateTrashSettingsMutationError = ErrorType<
  | UpdateTrashSettings401
  | UpdateTrashSettings403
  | UpdateTrashSettings409
  | UpdateTrashSettings422
  | UpdateTrashSettings500
  | UpdateTrashSettings503
>;
export type UpdateTrashSettingsMutationVariables = { data: SettingsInputBody };

/**
 * @summary Change the TRaSH Guides settings by key, all or none
 */
export const useUpdateTrashSettings = <
  TError = ErrorType<
    | UpdateTrashSettings401
    | UpdateTrashSettings403
    | UpdateTrashSettings409
    | UpdateTrashSettings422
    | UpdateTrashSettings500
    | UpdateTrashSettings503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof updateTrashSettings>>,
      TError,
      UpdateTrashSettingsMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof updateTrashSettings>>,
  TError,
  UpdateTrashSettingsMutationVariables,
  TContext
> => {
  return useMutation(getUpdateTrashSettingsMutationOptions(options), queryClient);
};
export const getAddTrashTargetUrl = (params?: AddTrashTargetParams) => {
  const normalizedParams = new URLSearchParams();

  Object.entries(params || {}).forEach(([key, value]) => {
    if (value !== undefined) {
      normalizedParams.append(key, value === null ? "null" : String(value));
    }
  });

  const stringifiedParams = normalizedParams.toString();

  return stringifiedParams.length > 0
    ? `/api/v1/trash-guides/targets?${stringifiedParams}`
    : `/api/v1/trash-guides/targets`;
};

/**
 * @summary Add a TRaSH Guides quality profile as a Target, with the Custom Formats it needs, and follow it
 */
export const addTrashTarget = async (
  addTargetInputBody: AddTargetInputBody,
  params?: AddTrashTargetParams,
  options?: Parameters<typeof apiFetch>[1],
): Promise<TrashTargetAdded> => {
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
  return apiFetch<TrashTargetAdded>(getAddTrashTargetUrl(params), {
    ...options,
    method: "POST",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(addTargetInputBody),
  });
};

export const getAddTrashTargetMutationKey = () => ["addTrashTarget"] as const;

export const getAddTrashTargetMutationOptions = <
  TError = ErrorType<
    | AddTrashTarget401
    | AddTrashTarget403
    | AddTrashTarget409
    | AddTrashTarget422
    | AddTrashTarget500
    | AddTrashTarget503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof addTrashTarget>>,
    TError,
    AddTrashTargetMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof addTrashTarget>>,
  TError,
  AddTrashTargetMutationVariables,
  TContext
> => {
  const mutationKey = getAddTrashTargetMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof addTrashTarget>>,
    AddTrashTargetMutationVariables
  > = (props) => {
    const { data, params } = props ?? {};

    return addTrashTarget(data, params, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type AddTrashTargetMutationResult = NonNullable<Awaited<ReturnType<typeof addTrashTarget>>>;
export type AddTrashTargetMutationBody = AddTargetInputBody;
export type AddTrashTargetMutationError = ErrorType<
  | AddTrashTarget401
  | AddTrashTarget403
  | AddTrashTarget409
  | AddTrashTarget422
  | AddTrashTarget500
  | AddTrashTarget503
>;
export type AddTrashTargetMutationVariables = {
  data: AddTargetInputBody;
  params?: AddTrashTargetParams;
};

/**
 * @summary Add a TRaSH Guides quality profile as a Target, with the Custom Formats it needs, and follow it
 */
export const useAddTrashTarget = <
  TError = ErrorType<
    | AddTrashTarget401
    | AddTrashTarget403
    | AddTrashTarget409
    | AddTrashTarget422
    | AddTrashTarget500
    | AddTrashTarget503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof addTrashTarget>>,
      TError,
      AddTrashTargetMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof addTrashTarget>>,
  TError,
  AddTrashTargetMutationVariables,
  TContext
> => {
  return useMutation(getAddTrashTargetMutationOptions(options), queryClient);
};
export const getListTrashTrackingUrl = (params?: ListTrashTrackingParams) => {
  const normalizedParams = new URLSearchParams();

  Object.entries(params || {}).forEach(([key, value]) => {
    if (value !== undefined) {
      normalizedParams.append(key, value === null ? "null" : String(value));
    }
  });

  const stringifiedParams = normalizedParams.toString();

  return stringifiedParams.length > 0
    ? `/api/v1/trash-guides/tracking?${stringifiedParams}`
    : `/api/v1/trash-guides/tracking`;
};

/**
 * @summary List what follows TRaSH Guides, with each thing's fields changed here
 */
export const listTrashTracking = async (
  params?: ListTrashTrackingParams,
  options?: Parameters<typeof apiFetch>[1],
): Promise<TrashTrackingList> => {
  return apiFetch<TrashTrackingList>(getListTrashTrackingUrl(params), {
    ...options,
    method: "GET",
  });
};

export const getListTrashTrackingQueryKey = (params?: ListTrashTrackingParams) => {
  return [`/api/v1/trash-guides/tracking`, ...(params ? [params] : [])] as const;
};

export const getListTrashTrackingSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof listTrashTracking>>,
  TError = ErrorType<
    | ListTrashTracking401
    | ListTrashTracking403
    | ListTrashTracking409
    | ListTrashTracking422
    | ListTrashTracking500
    | ListTrashTracking503
  >,
>(
  params?: ListTrashTrackingParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listTrashTracking>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getListTrashTrackingQueryKey(params);

  const queryFn: QueryFunction<Awaited<ReturnType<typeof listTrashTracking>>> = ({ signal }) =>
    listTrashTracking(params, { signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof listTrashTracking>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type ListTrashTrackingSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof listTrashTracking>>
>;
export type ListTrashTrackingSuspenseQueryError = ErrorType<
  | ListTrashTracking401
  | ListTrashTracking403
  | ListTrashTracking409
  | ListTrashTracking422
  | ListTrashTracking500
  | ListTrashTracking503
>;

export function useListTrashTrackingSuspense<
  TData = Awaited<ReturnType<typeof listTrashTracking>>,
  TError = ErrorType<
    | ListTrashTracking401
    | ListTrashTracking403
    | ListTrashTracking409
    | ListTrashTracking422
    | ListTrashTracking500
    | ListTrashTracking503
  >,
>(
  params: undefined | ListTrashTrackingParams,
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listTrashTracking>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListTrashTrackingSuspense<
  TData = Awaited<ReturnType<typeof listTrashTracking>>,
  TError = ErrorType<
    | ListTrashTracking401
    | ListTrashTracking403
    | ListTrashTracking409
    | ListTrashTracking422
    | ListTrashTracking500
    | ListTrashTracking503
  >,
>(
  params?: ListTrashTrackingParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listTrashTracking>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useListTrashTrackingSuspense<
  TData = Awaited<ReturnType<typeof listTrashTracking>>,
  TError = ErrorType<
    | ListTrashTracking401
    | ListTrashTracking403
    | ListTrashTracking409
    | ListTrashTracking422
    | ListTrashTracking500
    | ListTrashTracking503
  >,
>(
  params?: ListTrashTrackingParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listTrashTracking>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary List what follows TRaSH Guides, with each thing's fields changed here
 */

export function useListTrashTrackingSuspense<
  TData = Awaited<ReturnType<typeof listTrashTracking>>,
  TError = ErrorType<
    | ListTrashTracking401
    | ListTrashTracking403
    | ListTrashTracking409
    | ListTrashTracking422
    | ListTrashTracking500
    | ListTrashTracking503
  >,
>(
  params?: ListTrashTrackingParams,
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof listTrashTracking>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getListTrashTrackingSuspenseQueryOptions(params, options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getStopTrashTrackingUrl = (trackingId: string) => {
  return `/api/v1/trash-guides/tracking/${trackingId}`;
};

/**
 * @summary Keep a tracked thing as the Admin's own: it stops following TRaSH Guides and stays as it is
 */
export const stopTrashTracking = async (
  trackingId: string,
  options?: Parameters<typeof apiFetch>[1],
): Promise<void> => {
  return apiFetch<void>(getStopTrashTrackingUrl(trackingId), {
    ...options,
    method: "DELETE",
  });
};

export const getStopTrashTrackingMutationKey = () => ["stopTrashTracking"] as const;

export const getStopTrashTrackingMutationOptions = <
  TError = ErrorType<
    | StopTrashTracking401
    | StopTrashTracking403
    | StopTrashTracking404
    | StopTrashTracking409
    | StopTrashTracking422
    | StopTrashTracking500
    | StopTrashTracking503
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof stopTrashTracking>>,
    TError,
    StopTrashTrackingMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof stopTrashTracking>>,
  TError,
  StopTrashTrackingMutationVariables,
  TContext
> => {
  const mutationKey = getStopTrashTrackingMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof stopTrashTracking>>,
    StopTrashTrackingMutationVariables
  > = (props) => {
    const { trackingId } = props ?? {};

    return stopTrashTracking(trackingId, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type StopTrashTrackingMutationResult = NonNullable<
  Awaited<ReturnType<typeof stopTrashTracking>>
>;

export type StopTrashTrackingMutationError = ErrorType<
  | StopTrashTracking401
  | StopTrashTracking403
  | StopTrashTracking404
  | StopTrashTracking409
  | StopTrashTracking422
  | StopTrashTracking500
  | StopTrashTracking503
>;
export type StopTrashTrackingMutationVariables = { trackingId: string };

/**
 * @summary Keep a tracked thing as the Admin's own: it stops following TRaSH Guides and stays as it is
 */
export const useStopTrashTracking = <
  TError = ErrorType<
    | StopTrashTracking401
    | StopTrashTracking403
    | StopTrashTracking404
    | StopTrashTracking409
    | StopTrashTracking422
    | StopTrashTracking500
    | StopTrashTracking503
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof stopTrashTracking>>,
      TError,
      StopTrashTrackingMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof stopTrashTracking>>,
  TError,
  StopTrashTrackingMutationVariables,
  TContext
> => {
  return useMutation(getStopTrashTrackingMutationOptions(options), queryClient);
};
