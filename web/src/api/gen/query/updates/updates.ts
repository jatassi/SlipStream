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
  CancelUpdate401,
  CancelUpdate403,
  CancelUpdate409,
  CancelUpdate500,
  CancelUpdate501,
  CheckForUpdates401,
  CheckForUpdates403,
  CheckForUpdates409,
  CheckForUpdates500,
  CheckForUpdates501,
  GetUpdateSettings401,
  GetUpdateSettings403,
  GetUpdateSettings409,
  GetUpdateSettings500,
  GetUpdateSettings501,
  GetUpdates401,
  GetUpdates403,
  GetUpdates409,
  GetUpdates500,
  GetUpdates501,
  InstallInputBody,
  InstallUpdate401,
  InstallUpdate403,
  InstallUpdate409,
  InstallUpdate422,
  InstallUpdate500,
  InstallUpdate501,
  PreviewRollback401,
  PreviewRollback403,
  PreviewRollback409,
  PreviewRollback500,
  PreviewRollback501,
  PreviewUpdate401,
  PreviewUpdate403,
  PreviewUpdate409,
  PreviewUpdate500,
  PreviewUpdate501,
  RetryNodeUpdate401,
  RetryNodeUpdate403,
  RetryNodeUpdate404,
  RetryNodeUpdate409,
  RetryNodeUpdate422,
  RetryNodeUpdate500,
  RetryNodeUpdate501,
  RollBack401,
  RollBack403,
  RollBack409,
  RollBack422,
  RollBack500,
  RollBack501,
  RollBackInputBody,
  SettingsInputBody,
  UpdateUpdateSettings401,
  UpdateUpdateSettings403,
  UpdateUpdateSettings409,
  UpdateUpdateSettings422,
  UpdateUpdateSettings500,
  UpdateUpdateSettings501,
  UpdatesPreview,
  UpdatesRollbackPreview,
  UpdatesUpdateSettings,
  UpdatesView,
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

export const getGetUpdateSettingsUrl = () => {
  return `/api/v1/update-settings`;
};

/**
 * @summary Get the Updates settings
 */
export const getUpdateSettings = async (
  options?: Parameters<typeof apiFetch>[1],
): Promise<UpdatesUpdateSettings> => {
  return apiFetch<UpdatesUpdateSettings>(getGetUpdateSettingsUrl(), {
    ...options,
    method: "GET",
  });
};

export const getGetUpdateSettingsQueryKey = () => {
  return [`/api/v1/update-settings`] as const;
};

export const getGetUpdateSettingsSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof getUpdateSettings>>,
  TError = ErrorType<
    | GetUpdateSettings401
    | GetUpdateSettings403
    | GetUpdateSettings409
    | GetUpdateSettings500
    | GetUpdateSettings501
  >,
>(options?: {
  query?: Partial<
    UseSuspenseQueryOptions<Awaited<ReturnType<typeof getUpdateSettings>>, TError, TData>
  >;
  request?: SecondParameter<typeof apiFetch>;
}) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getGetUpdateSettingsQueryKey();

  const queryFn: QueryFunction<Awaited<ReturnType<typeof getUpdateSettings>>> = ({ signal }) =>
    getUpdateSettings({ signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof getUpdateSettings>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type GetUpdateSettingsSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof getUpdateSettings>>
>;
export type GetUpdateSettingsSuspenseQueryError = ErrorType<
  | GetUpdateSettings401
  | GetUpdateSettings403
  | GetUpdateSettings409
  | GetUpdateSettings500
  | GetUpdateSettings501
>;

export function useGetUpdateSettingsSuspense<
  TData = Awaited<ReturnType<typeof getUpdateSettings>>,
  TError = ErrorType<
    | GetUpdateSettings401
    | GetUpdateSettings403
    | GetUpdateSettings409
    | GetUpdateSettings500
    | GetUpdateSettings501
  >,
>(
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getUpdateSettings>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetUpdateSettingsSuspense<
  TData = Awaited<ReturnType<typeof getUpdateSettings>>,
  TError = ErrorType<
    | GetUpdateSettings401
    | GetUpdateSettings403
    | GetUpdateSettings409
    | GetUpdateSettings500
    | GetUpdateSettings501
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getUpdateSettings>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetUpdateSettingsSuspense<
  TData = Awaited<ReturnType<typeof getUpdateSettings>>,
  TError = ErrorType<
    | GetUpdateSettings401
    | GetUpdateSettings403
    | GetUpdateSettings409
    | GetUpdateSettings500
    | GetUpdateSettings501
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getUpdateSettings>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary Get the Updates settings
 */

export function useGetUpdateSettingsSuspense<
  TData = Awaited<ReturnType<typeof getUpdateSettings>>,
  TError = ErrorType<
    | GetUpdateSettings401
    | GetUpdateSettings403
    | GetUpdateSettings409
    | GetUpdateSettings500
    | GetUpdateSettings501
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getUpdateSettings>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getGetUpdateSettingsSuspenseQueryOptions(options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getUpdateUpdateSettingsUrl = () => {
  return `/api/v1/update-settings`;
};

/**
 * @summary Change Updates settings by key, all or none
 */
export const updateUpdateSettings = async (
  settingsInputBody: SettingsInputBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<UpdatesUpdateSettings> => {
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
  return apiFetch<UpdatesUpdateSettings>(getUpdateUpdateSettingsUrl(), {
    ...options,
    method: "PATCH",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(settingsInputBody),
  });
};

export const getUpdateUpdateSettingsMutationKey = () => ["updateUpdateSettings"] as const;

export const getUpdateUpdateSettingsMutationOptions = <
  TError = ErrorType<
    | UpdateUpdateSettings401
    | UpdateUpdateSettings403
    | UpdateUpdateSettings409
    | UpdateUpdateSettings422
    | UpdateUpdateSettings500
    | UpdateUpdateSettings501
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof updateUpdateSettings>>,
    TError,
    UpdateUpdateSettingsMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof updateUpdateSettings>>,
  TError,
  UpdateUpdateSettingsMutationVariables,
  TContext
> => {
  const mutationKey = getUpdateUpdateSettingsMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof updateUpdateSettings>>,
    UpdateUpdateSettingsMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return updateUpdateSettings(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type UpdateUpdateSettingsMutationResult = NonNullable<
  Awaited<ReturnType<typeof updateUpdateSettings>>
>;
export type UpdateUpdateSettingsMutationBody = SettingsInputBody;
export type UpdateUpdateSettingsMutationError = ErrorType<
  | UpdateUpdateSettings401
  | UpdateUpdateSettings403
  | UpdateUpdateSettings409
  | UpdateUpdateSettings422
  | UpdateUpdateSettings500
  | UpdateUpdateSettings501
>;
export type UpdateUpdateSettingsMutationVariables = { data: SettingsInputBody };

/**
 * @summary Change Updates settings by key, all or none
 */
export const useUpdateUpdateSettings = <
  TError = ErrorType<
    | UpdateUpdateSettings401
    | UpdateUpdateSettings403
    | UpdateUpdateSettings409
    | UpdateUpdateSettings422
    | UpdateUpdateSettings500
    | UpdateUpdateSettings501
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof updateUpdateSettings>>,
      TError,
      UpdateUpdateSettingsMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof updateUpdateSettings>>,
  TError,
  UpdateUpdateSettingsMutationVariables,
  TContext
> => {
  return useMutation(getUpdateUpdateSettingsMutationOptions(options), queryClient);
};
export const getGetUpdatesUrl = () => {
  return `/api/v1/updates`;
};

/**
 * @summary Get the version of every Node, the newest version and how an update or rollback stands
 */
export const getUpdates = async (
  options?: Parameters<typeof apiFetch>[1],
): Promise<UpdatesView> => {
  return apiFetch<UpdatesView>(getGetUpdatesUrl(), {
    ...options,
    method: "GET",
  });
};

export const getGetUpdatesQueryKey = () => {
  return [`/api/v1/updates`] as const;
};

export const getGetUpdatesSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof getUpdates>>,
  TError = ErrorType<GetUpdates401 | GetUpdates403 | GetUpdates409 | GetUpdates500 | GetUpdates501>,
>(options?: {
  query?: Partial<UseSuspenseQueryOptions<Awaited<ReturnType<typeof getUpdates>>, TError, TData>>;
  request?: SecondParameter<typeof apiFetch>;
}) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getGetUpdatesQueryKey();

  const queryFn: QueryFunction<Awaited<ReturnType<typeof getUpdates>>> = ({ signal }) =>
    getUpdates({ signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof getUpdates>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type GetUpdatesSuspenseQueryResult = NonNullable<Awaited<ReturnType<typeof getUpdates>>>;
export type GetUpdatesSuspenseQueryError = ErrorType<
  GetUpdates401 | GetUpdates403 | GetUpdates409 | GetUpdates500 | GetUpdates501
>;

export function useGetUpdatesSuspense<
  TData = Awaited<ReturnType<typeof getUpdates>>,
  TError = ErrorType<GetUpdates401 | GetUpdates403 | GetUpdates409 | GetUpdates500 | GetUpdates501>,
>(
  options: {
    query: Partial<UseSuspenseQueryOptions<Awaited<ReturnType<typeof getUpdates>>, TError, TData>>;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetUpdatesSuspense<
  TData = Awaited<ReturnType<typeof getUpdates>>,
  TError = ErrorType<GetUpdates401 | GetUpdates403 | GetUpdates409 | GetUpdates500 | GetUpdates501>,
>(
  options?: {
    query?: Partial<UseSuspenseQueryOptions<Awaited<ReturnType<typeof getUpdates>>, TError, TData>>;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetUpdatesSuspense<
  TData = Awaited<ReturnType<typeof getUpdates>>,
  TError = ErrorType<GetUpdates401 | GetUpdates403 | GetUpdates409 | GetUpdates500 | GetUpdates501>,
>(
  options?: {
    query?: Partial<UseSuspenseQueryOptions<Awaited<ReturnType<typeof getUpdates>>, TError, TData>>;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary Get the version of every Node, the newest version and how an update or rollback stands
 */

export function useGetUpdatesSuspense<
  TData = Awaited<ReturnType<typeof getUpdates>>,
  TError = ErrorType<GetUpdates401 | GetUpdates403 | GetUpdates409 | GetUpdates500 | GetUpdates501>,
>(
  options?: {
    query?: Partial<UseSuspenseQueryOptions<Awaited<ReturnType<typeof getUpdates>>, TError, TData>>;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getGetUpdatesSuspenseQueryOptions(options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getCancelUpdateUrl = () => {
  return `/api/v1/updates/cancel`;
};

/**
 * @summary Cancel the running update before SlipStream replaces its files
 */
export const cancelUpdate = async (options?: Parameters<typeof apiFetch>[1]): Promise<void> => {
  return apiFetch<void>(getCancelUpdateUrl(), {
    ...options,
    method: "POST",
  });
};

export const getCancelUpdateMutationKey = () => ["cancelUpdate"] as const;

export const getCancelUpdateMutationOptions = <
  TError = ErrorType<
    CancelUpdate401 | CancelUpdate403 | CancelUpdate409 | CancelUpdate500 | CancelUpdate501
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<Awaited<ReturnType<typeof cancelUpdate>>, TError, void, TContext>;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<Awaited<ReturnType<typeof cancelUpdate>>, TError, void, TContext> => {
  const mutationKey = getCancelUpdateMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<Awaited<ReturnType<typeof cancelUpdate>>, void> = () => {
    return cancelUpdate(requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type CancelUpdateMutationResult = NonNullable<Awaited<ReturnType<typeof cancelUpdate>>>;

export type CancelUpdateMutationError = ErrorType<
  CancelUpdate401 | CancelUpdate403 | CancelUpdate409 | CancelUpdate500 | CancelUpdate501
>;

/**
 * @summary Cancel the running update before SlipStream replaces its files
 */
export const useCancelUpdate = <
  TError = ErrorType<
    CancelUpdate401 | CancelUpdate403 | CancelUpdate409 | CancelUpdate500 | CancelUpdate501
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<Awaited<ReturnType<typeof cancelUpdate>>, TError, void, TContext>;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<Awaited<ReturnType<typeof cancelUpdate>>, TError, void, TContext> => {
  return useMutation(getCancelUpdateMutationOptions(options), queryClient);
};
export const getCheckForUpdatesUrl = () => {
  return `/api/v1/updates/check`;
};

/**
 * @summary Ask GitHub for new versions now. The Update check task's run shows how it went
 */
export const checkForUpdates = async (options?: Parameters<typeof apiFetch>[1]): Promise<void> => {
  return apiFetch<void>(getCheckForUpdatesUrl(), {
    ...options,
    method: "POST",
  });
};

export const getCheckForUpdatesMutationKey = () => ["checkForUpdates"] as const;

export const getCheckForUpdatesMutationOptions = <
  TError = ErrorType<
    | CheckForUpdates401
    | CheckForUpdates403
    | CheckForUpdates409
    | CheckForUpdates500
    | CheckForUpdates501
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof checkForUpdates>>,
    TError,
    void,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<Awaited<ReturnType<typeof checkForUpdates>>, TError, void, TContext> => {
  const mutationKey = getCheckForUpdatesMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<Awaited<ReturnType<typeof checkForUpdates>>, void> = () => {
    return checkForUpdates(requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type CheckForUpdatesMutationResult = NonNullable<
  Awaited<ReturnType<typeof checkForUpdates>>
>;

export type CheckForUpdatesMutationError = ErrorType<
  | CheckForUpdates401
  | CheckForUpdates403
  | CheckForUpdates409
  | CheckForUpdates500
  | CheckForUpdates501
>;

/**
 * @summary Ask GitHub for new versions now. The Update check task's run shows how it went
 */
export const useCheckForUpdates = <
  TError = ErrorType<
    | CheckForUpdates401
    | CheckForUpdates403
    | CheckForUpdates409
    | CheckForUpdates500
    | CheckForUpdates501
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof checkForUpdates>>,
      TError,
      void,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<Awaited<ReturnType<typeof checkForUpdates>>, TError, void, TContext> => {
  return useMutation(getCheckForUpdatesMutationOptions(options), queryClient);
};
export const getInstallUpdateUrl = () => {
  return `/api/v1/updates/install`;
};

/**
 * @summary Install the newest version now, on every Node, ignoring the Maintenance window and the wait
 */
export const installUpdate = async (
  installInputBody: InstallInputBody,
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
  return apiFetch<void>(getInstallUpdateUrl(), {
    ...options,
    method: "POST",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(installInputBody),
  });
};

export const getInstallUpdateMutationKey = () => ["installUpdate"] as const;

export const getInstallUpdateMutationOptions = <
  TError = ErrorType<
    | InstallUpdate401
    | InstallUpdate403
    | InstallUpdate409
    | InstallUpdate422
    | InstallUpdate500
    | InstallUpdate501
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof installUpdate>>,
    TError,
    InstallUpdateMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof installUpdate>>,
  TError,
  InstallUpdateMutationVariables,
  TContext
> => {
  const mutationKey = getInstallUpdateMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof installUpdate>>,
    InstallUpdateMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return installUpdate(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type InstallUpdateMutationResult = NonNullable<Awaited<ReturnType<typeof installUpdate>>>;
export type InstallUpdateMutationBody = InstallInputBody;
export type InstallUpdateMutationError = ErrorType<
  | InstallUpdate401
  | InstallUpdate403
  | InstallUpdate409
  | InstallUpdate422
  | InstallUpdate500
  | InstallUpdate501
>;
export type InstallUpdateMutationVariables = { data: InstallInputBody };

/**
 * @summary Install the newest version now, on every Node, ignoring the Maintenance window and the wait
 */
export const useInstallUpdate = <
  TError = ErrorType<
    | InstallUpdate401
    | InstallUpdate403
    | InstallUpdate409
    | InstallUpdate422
    | InstallUpdate500
    | InstallUpdate501
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof installUpdate>>,
      TError,
      InstallUpdateMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof installUpdate>>,
  TError,
  InstallUpdateMutationVariables,
  TContext
> => {
  return useMutation(getInstallUpdateMutationOptions(options), queryClient);
};
export const getPreviewUpdateUrl = () => {
  return `/api/v1/updates/install/preview`;
};

/**
 * @summary Get what Update now installs and what it stops
 */
export const previewUpdate = async (
  options?: Parameters<typeof apiFetch>[1],
): Promise<UpdatesPreview> => {
  return apiFetch<UpdatesPreview>(getPreviewUpdateUrl(), {
    ...options,
    method: "GET",
  });
};

export const getPreviewUpdateQueryKey = () => {
  return [`/api/v1/updates/install/preview`] as const;
};

export const getPreviewUpdateSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof previewUpdate>>,
  TError = ErrorType<
    PreviewUpdate401 | PreviewUpdate403 | PreviewUpdate409 | PreviewUpdate500 | PreviewUpdate501
  >,
>(options?: {
  query?: Partial<
    UseSuspenseQueryOptions<Awaited<ReturnType<typeof previewUpdate>>, TError, TData>
  >;
  request?: SecondParameter<typeof apiFetch>;
}) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getPreviewUpdateQueryKey();

  const queryFn: QueryFunction<Awaited<ReturnType<typeof previewUpdate>>> = ({ signal }) =>
    previewUpdate({ signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof previewUpdate>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type PreviewUpdateSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof previewUpdate>>
>;
export type PreviewUpdateSuspenseQueryError = ErrorType<
  PreviewUpdate401 | PreviewUpdate403 | PreviewUpdate409 | PreviewUpdate500 | PreviewUpdate501
>;

export function usePreviewUpdateSuspense<
  TData = Awaited<ReturnType<typeof previewUpdate>>,
  TError = ErrorType<
    PreviewUpdate401 | PreviewUpdate403 | PreviewUpdate409 | PreviewUpdate500 | PreviewUpdate501
  >,
>(
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof previewUpdate>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function usePreviewUpdateSuspense<
  TData = Awaited<ReturnType<typeof previewUpdate>>,
  TError = ErrorType<
    PreviewUpdate401 | PreviewUpdate403 | PreviewUpdate409 | PreviewUpdate500 | PreviewUpdate501
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof previewUpdate>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function usePreviewUpdateSuspense<
  TData = Awaited<ReturnType<typeof previewUpdate>>,
  TError = ErrorType<
    PreviewUpdate401 | PreviewUpdate403 | PreviewUpdate409 | PreviewUpdate500 | PreviewUpdate501
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof previewUpdate>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary Get what Update now installs and what it stops
 */

export function usePreviewUpdateSuspense<
  TData = Awaited<ReturnType<typeof previewUpdate>>,
  TError = ErrorType<
    PreviewUpdate401 | PreviewUpdate403 | PreviewUpdate409 | PreviewUpdate500 | PreviewUpdate501
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof previewUpdate>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getPreviewUpdateSuspenseQueryOptions(options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getRetryNodeUpdateUrl = (node: string) => {
  return `/api/v1/updates/nodes/${node}/retry`;
};

/**
 * @summary Try a Node's failed update again now
 */
export const retryNodeUpdate = async (
  node: string,
  options?: Parameters<typeof apiFetch>[1],
): Promise<void> => {
  return apiFetch<void>(getRetryNodeUpdateUrl(node), {
    ...options,
    method: "POST",
  });
};

export const getRetryNodeUpdateMutationKey = () => ["retryNodeUpdate"] as const;

export const getRetryNodeUpdateMutationOptions = <
  TError = ErrorType<
    | RetryNodeUpdate401
    | RetryNodeUpdate403
    | RetryNodeUpdate404
    | RetryNodeUpdate409
    | RetryNodeUpdate422
    | RetryNodeUpdate500
    | RetryNodeUpdate501
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof retryNodeUpdate>>,
    TError,
    RetryNodeUpdateMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof retryNodeUpdate>>,
  TError,
  RetryNodeUpdateMutationVariables,
  TContext
> => {
  const mutationKey = getRetryNodeUpdateMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof retryNodeUpdate>>,
    RetryNodeUpdateMutationVariables
  > = (props) => {
    const { node } = props ?? {};

    return retryNodeUpdate(node, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type RetryNodeUpdateMutationResult = NonNullable<
  Awaited<ReturnType<typeof retryNodeUpdate>>
>;

export type RetryNodeUpdateMutationError = ErrorType<
  | RetryNodeUpdate401
  | RetryNodeUpdate403
  | RetryNodeUpdate404
  | RetryNodeUpdate409
  | RetryNodeUpdate422
  | RetryNodeUpdate500
  | RetryNodeUpdate501
>;
export type RetryNodeUpdateMutationVariables = { node: string };

/**
 * @summary Try a Node's failed update again now
 */
export const useRetryNodeUpdate = <
  TError = ErrorType<
    | RetryNodeUpdate401
    | RetryNodeUpdate403
    | RetryNodeUpdate404
    | RetryNodeUpdate409
    | RetryNodeUpdate422
    | RetryNodeUpdate500
    | RetryNodeUpdate501
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof retryNodeUpdate>>,
      TError,
      RetryNodeUpdateMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof retryNodeUpdate>>,
  TError,
  RetryNodeUpdateMutationVariables,
  TContext
> => {
  return useMutation(getRetryNodeUpdateMutationOptions(options), queryClient);
};
export const getRollBackUrl = () => {
  return `/api/v1/updates/rollback`;
};

/**
 * @summary Go back to the previous version and restore the Backup taken before the update
 */
export const rollBack = async (
  rollBackInputBody: RollBackInputBody,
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
  return apiFetch<void>(getRollBackUrl(), {
    ...options,
    method: "POST",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(rollBackInputBody),
  });
};

export const getRollBackMutationKey = () => ["rollBack"] as const;

export const getRollBackMutationOptions = <
  TError = ErrorType<
    RollBack401 | RollBack403 | RollBack409 | RollBack422 | RollBack500 | RollBack501
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof rollBack>>,
    TError,
    RollBackMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof rollBack>>,
  TError,
  RollBackMutationVariables,
  TContext
> => {
  const mutationKey = getRollBackMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof rollBack>>,
    RollBackMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return rollBack(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type RollBackMutationResult = NonNullable<Awaited<ReturnType<typeof rollBack>>>;
export type RollBackMutationBody = RollBackInputBody;
export type RollBackMutationError = ErrorType<
  RollBack401 | RollBack403 | RollBack409 | RollBack422 | RollBack500 | RollBack501
>;
export type RollBackMutationVariables = { data: RollBackInputBody };

/**
 * @summary Go back to the previous version and restore the Backup taken before the update
 */
export const useRollBack = <
  TError = ErrorType<
    RollBack401 | RollBack403 | RollBack409 | RollBack422 | RollBack500 | RollBack501
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof rollBack>>,
      TError,
      RollBackMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof rollBack>>,
  TError,
  RollBackMutationVariables,
  TContext
> => {
  return useMutation(getRollBackMutationOptions(options), queryClient);
};
export const getPreviewRollbackUrl = () => {
  return `/api/v1/updates/rollback/preview`;
};

/**
 * @summary Get the version Roll back returns to, the Backup it restores and what that undoes
 */
export const previewRollback = async (
  options?: Parameters<typeof apiFetch>[1],
): Promise<UpdatesRollbackPreview> => {
  return apiFetch<UpdatesRollbackPreview>(getPreviewRollbackUrl(), {
    ...options,
    method: "GET",
  });
};

export const getPreviewRollbackQueryKey = () => {
  return [`/api/v1/updates/rollback/preview`] as const;
};

export const getPreviewRollbackSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof previewRollback>>,
  TError = ErrorType<
    | PreviewRollback401
    | PreviewRollback403
    | PreviewRollback409
    | PreviewRollback500
    | PreviewRollback501
  >,
>(options?: {
  query?: Partial<
    UseSuspenseQueryOptions<Awaited<ReturnType<typeof previewRollback>>, TError, TData>
  >;
  request?: SecondParameter<typeof apiFetch>;
}) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getPreviewRollbackQueryKey();

  const queryFn: QueryFunction<Awaited<ReturnType<typeof previewRollback>>> = ({ signal }) =>
    previewRollback({ signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof previewRollback>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type PreviewRollbackSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof previewRollback>>
>;
export type PreviewRollbackSuspenseQueryError = ErrorType<
  | PreviewRollback401
  | PreviewRollback403
  | PreviewRollback409
  | PreviewRollback500
  | PreviewRollback501
>;

export function usePreviewRollbackSuspense<
  TData = Awaited<ReturnType<typeof previewRollback>>,
  TError = ErrorType<
    | PreviewRollback401
    | PreviewRollback403
    | PreviewRollback409
    | PreviewRollback500
    | PreviewRollback501
  >,
>(
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof previewRollback>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function usePreviewRollbackSuspense<
  TData = Awaited<ReturnType<typeof previewRollback>>,
  TError = ErrorType<
    | PreviewRollback401
    | PreviewRollback403
    | PreviewRollback409
    | PreviewRollback500
    | PreviewRollback501
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof previewRollback>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function usePreviewRollbackSuspense<
  TData = Awaited<ReturnType<typeof previewRollback>>,
  TError = ErrorType<
    | PreviewRollback401
    | PreviewRollback403
    | PreviewRollback409
    | PreviewRollback500
    | PreviewRollback501
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof previewRollback>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary Get the version Roll back returns to, the Backup it restores and what that undoes
 */

export function usePreviewRollbackSuspense<
  TData = Awaited<ReturnType<typeof previewRollback>>,
  TError = ErrorType<
    | PreviewRollback401
    | PreviewRollback403
    | PreviewRollback409
    | PreviewRollback500
    | PreviewRollback501
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof previewRollback>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getPreviewRollbackSuspenseQueryOptions(options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}
