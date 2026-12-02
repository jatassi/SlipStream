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
  AcceptCertificateTerms401,
  AcceptCertificateTerms403,
  AcceptCertificateTerms409,
  AcceptCertificateTerms422,
  AcceptCertificateTerms500,
  AcceptCertificateTerms501,
  CertificatesCertificate,
  CertificatesSettings,
  FilesInputBody,
  GetCertificate401,
  GetCertificate403,
  GetCertificate409,
  GetCertificate500,
  GetCertificate501,
  GetCertificateSettings401,
  GetCertificateSettings403,
  GetCertificateSettings409,
  GetCertificateSettings500,
  GetCertificateSettings501,
  NameInputBody,
  PatchCertificateSettings401,
  PatchCertificateSettings403,
  PatchCertificateSettings409,
  PatchCertificateSettings422,
  PatchCertificateSettings500,
  PatchCertificateSettings501,
  SetCertificateFiles401,
  SetCertificateFiles403,
  SetCertificateFiles409,
  SetCertificateFiles422,
  SetCertificateFiles500,
  SetCertificateFiles501,
  SetCertificateName401,
  SetCertificateName403,
  SetCertificateName409,
  SetCertificateName422,
  SetCertificateName500,
  SetCertificateName501,
  SetCertificateSource401,
  SetCertificateSource403,
  SetCertificateSource409,
  SetCertificateSource422,
  SetCertificateSource500,
  SetCertificateSource501,
  SettingsInputBody,
  SourceInputBody,
  TermsInputBody,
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

export const getGetCertificateUrl = () => {
  return `/api/v1/certificates`;
};

/**
 * @summary Get the certificate for the UI and portal through the Relay Node: its name, source and stage
 */
export const getCertificate = async (
  options?: Parameters<typeof apiFetch>[1],
): Promise<CertificatesCertificate> => {
  return apiFetch<CertificatesCertificate>(getGetCertificateUrl(), {
    ...options,
    method: "GET",
  });
};

export const getGetCertificateQueryKey = () => {
  return [`/api/v1/certificates`] as const;
};

export const getGetCertificateSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof getCertificate>>,
  TError = ErrorType<
    | GetCertificate401
    | GetCertificate403
    | GetCertificate409
    | GetCertificate500
    | GetCertificate501
  >,
>(options?: {
  query?: Partial<
    UseSuspenseQueryOptions<Awaited<ReturnType<typeof getCertificate>>, TError, TData>
  >;
  request?: SecondParameter<typeof apiFetch>;
}) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getGetCertificateQueryKey();

  const queryFn: QueryFunction<Awaited<ReturnType<typeof getCertificate>>> = ({ signal }) =>
    getCertificate({ signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<Awaited<ReturnType<typeof getCertificate>>, TError, TData> & {
    queryKey: DataTag<QueryKey, TData, TError>;
  } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type GetCertificateSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof getCertificate>>
>;
export type GetCertificateSuspenseQueryError = ErrorType<
  GetCertificate401 | GetCertificate403 | GetCertificate409 | GetCertificate500 | GetCertificate501
>;

export function useGetCertificateSuspense<
  TData = Awaited<ReturnType<typeof getCertificate>>,
  TError = ErrorType<
    | GetCertificate401
    | GetCertificate403
    | GetCertificate409
    | GetCertificate500
    | GetCertificate501
  >,
>(
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getCertificate>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetCertificateSuspense<
  TData = Awaited<ReturnType<typeof getCertificate>>,
  TError = ErrorType<
    | GetCertificate401
    | GetCertificate403
    | GetCertificate409
    | GetCertificate500
    | GetCertificate501
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getCertificate>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetCertificateSuspense<
  TData = Awaited<ReturnType<typeof getCertificate>>,
  TError = ErrorType<
    | GetCertificate401
    | GetCertificate403
    | GetCertificate409
    | GetCertificate500
    | GetCertificate501
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getCertificate>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary Get the certificate for the UI and portal through the Relay Node: its name, source and stage
 */

export function useGetCertificateSuspense<
  TData = Awaited<ReturnType<typeof getCertificate>>,
  TError = ErrorType<
    | GetCertificate401
    | GetCertificate403
    | GetCertificate409
    | GetCertificate500
    | GetCertificate501
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getCertificate>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getGetCertificateSuspenseQueryOptions(options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getSetCertificateFilesUrl = () => {
  return `/api/v1/certificates/files`;
};

/**
 * @summary Use a certificate and key from files on the Controller, checked as they are saved
 */
export const setCertificateFiles = async (
  filesInputBody: FilesInputBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<CertificatesCertificate> => {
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
  return apiFetch<CertificatesCertificate>(getSetCertificateFilesUrl(), {
    ...options,
    method: "PUT",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(filesInputBody),
  });
};

export const getSetCertificateFilesMutationKey = () => ["setCertificateFiles"] as const;

export const getSetCertificateFilesMutationOptions = <
  TError = ErrorType<
    | SetCertificateFiles401
    | SetCertificateFiles403
    | SetCertificateFiles409
    | SetCertificateFiles422
    | SetCertificateFiles500
    | SetCertificateFiles501
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof setCertificateFiles>>,
    TError,
    SetCertificateFilesMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof setCertificateFiles>>,
  TError,
  SetCertificateFilesMutationVariables,
  TContext
> => {
  const mutationKey = getSetCertificateFilesMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof setCertificateFiles>>,
    SetCertificateFilesMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return setCertificateFiles(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type SetCertificateFilesMutationResult = NonNullable<
  Awaited<ReturnType<typeof setCertificateFiles>>
>;
export type SetCertificateFilesMutationBody = FilesInputBody;
export type SetCertificateFilesMutationError = ErrorType<
  | SetCertificateFiles401
  | SetCertificateFiles403
  | SetCertificateFiles409
  | SetCertificateFiles422
  | SetCertificateFiles500
  | SetCertificateFiles501
>;
export type SetCertificateFilesMutationVariables = { data: FilesInputBody };

/**
 * @summary Use a certificate and key from files on the Controller, checked as they are saved
 */
export const useSetCertificateFiles = <
  TError = ErrorType<
    | SetCertificateFiles401
    | SetCertificateFiles403
    | SetCertificateFiles409
    | SetCertificateFiles422
    | SetCertificateFiles500
    | SetCertificateFiles501
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof setCertificateFiles>>,
      TError,
      SetCertificateFilesMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof setCertificateFiles>>,
  TError,
  SetCertificateFilesMutationVariables,
  TContext
> => {
  return useMutation(getSetCertificateFilesMutationOptions(options), queryClient);
};
export const getSetCertificateNameUrl = () => {
  return `/api/v1/certificates/name`;
};

/**
 * @summary Set the domain name the certificate covers
 */
export const setCertificateName = async (
  nameInputBody: NameInputBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<CertificatesCertificate> => {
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
  return apiFetch<CertificatesCertificate>(getSetCertificateNameUrl(), {
    ...options,
    method: "PUT",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(nameInputBody),
  });
};

export const getSetCertificateNameMutationKey = () => ["setCertificateName"] as const;

export const getSetCertificateNameMutationOptions = <
  TError = ErrorType<
    | SetCertificateName401
    | SetCertificateName403
    | SetCertificateName409
    | SetCertificateName422
    | SetCertificateName500
    | SetCertificateName501
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof setCertificateName>>,
    TError,
    SetCertificateNameMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof setCertificateName>>,
  TError,
  SetCertificateNameMutationVariables,
  TContext
> => {
  const mutationKey = getSetCertificateNameMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof setCertificateName>>,
    SetCertificateNameMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return setCertificateName(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type SetCertificateNameMutationResult = NonNullable<
  Awaited<ReturnType<typeof setCertificateName>>
>;
export type SetCertificateNameMutationBody = NameInputBody;
export type SetCertificateNameMutationError = ErrorType<
  | SetCertificateName401
  | SetCertificateName403
  | SetCertificateName409
  | SetCertificateName422
  | SetCertificateName500
  | SetCertificateName501
>;
export type SetCertificateNameMutationVariables = { data: NameInputBody };

/**
 * @summary Set the domain name the certificate covers
 */
export const useSetCertificateName = <
  TError = ErrorType<
    | SetCertificateName401
    | SetCertificateName403
    | SetCertificateName409
    | SetCertificateName422
    | SetCertificateName500
    | SetCertificateName501
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof setCertificateName>>,
      TError,
      SetCertificateNameMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof setCertificateName>>,
  TError,
  SetCertificateNameMutationVariables,
  TContext
> => {
  return useMutation(getSetCertificateNameMutationOptions(options), queryClient);
};
export const getGetCertificateSettingsUrl = () => {
  return `/api/v1/certificates/settings`;
};

/**
 * @summary Get the certificate's settings
 */
export const getCertificateSettings = async (
  options?: Parameters<typeof apiFetch>[1],
): Promise<CertificatesSettings> => {
  return apiFetch<CertificatesSettings>(getGetCertificateSettingsUrl(), {
    ...options,
    method: "GET",
  });
};

export const getGetCertificateSettingsQueryKey = () => {
  return [`/api/v1/certificates/settings`] as const;
};

export const getGetCertificateSettingsSuspenseQueryOptions = <
  TData = Awaited<ReturnType<typeof getCertificateSettings>>,
  TError = ErrorType<
    | GetCertificateSettings401
    | GetCertificateSettings403
    | GetCertificateSettings409
    | GetCertificateSettings500
    | GetCertificateSettings501
  >,
>(options?: {
  query?: Partial<
    UseSuspenseQueryOptions<Awaited<ReturnType<typeof getCertificateSettings>>, TError, TData>
  >;
  request?: SecondParameter<typeof apiFetch>;
}) => {
  const { query: queryOptions, request: requestOptions } = options ?? {};

  const queryKey = queryOptions?.queryKey ?? getGetCertificateSettingsQueryKey();

  const queryFn: QueryFunction<Awaited<ReturnType<typeof getCertificateSettings>>> = ({ signal }) =>
    getCertificateSettings({ signal, ...requestOptions });

  return queryOptionsBuilder({
    queryKey,
    ...queryOptions,
    queryFn: queryOptions?.queryFn ?? queryFn,
  }) as UseSuspenseQueryOptions<
    Awaited<ReturnType<typeof getCertificateSettings>>,
    TError,
    TData
  > & { queryKey: DataTag<QueryKey, TData, TError> } & {
    throwOnError?: ((this: never, error: TError) => boolean) & { readonly __inferenceOnly: never };
  };
};

export type GetCertificateSettingsSuspenseQueryResult = NonNullable<
  Awaited<ReturnType<typeof getCertificateSettings>>
>;
export type GetCertificateSettingsSuspenseQueryError = ErrorType<
  | GetCertificateSettings401
  | GetCertificateSettings403
  | GetCertificateSettings409
  | GetCertificateSettings500
  | GetCertificateSettings501
>;

export function useGetCertificateSettingsSuspense<
  TData = Awaited<ReturnType<typeof getCertificateSettings>>,
  TError = ErrorType<
    | GetCertificateSettings401
    | GetCertificateSettings403
    | GetCertificateSettings409
    | GetCertificateSettings500
    | GetCertificateSettings501
  >,
>(
  options: {
    query: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getCertificateSettings>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetCertificateSettingsSuspense<
  TData = Awaited<ReturnType<typeof getCertificateSettings>>,
  TError = ErrorType<
    | GetCertificateSettings401
    | GetCertificateSettings403
    | GetCertificateSettings409
    | GetCertificateSettings500
    | GetCertificateSettings501
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getCertificateSettings>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
export function useGetCertificateSettingsSuspense<
  TData = Awaited<ReturnType<typeof getCertificateSettings>>,
  TError = ErrorType<
    | GetCertificateSettings401
    | GetCertificateSettings403
    | GetCertificateSettings409
    | GetCertificateSettings500
    | GetCertificateSettings501
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getCertificateSettings>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> };
/**
 * @summary Get the certificate's settings
 */

export function useGetCertificateSettingsSuspense<
  TData = Awaited<ReturnType<typeof getCertificateSettings>>,
  TError = ErrorType<
    | GetCertificateSettings401
    | GetCertificateSettings403
    | GetCertificateSettings409
    | GetCertificateSettings500
    | GetCertificateSettings501
  >,
>(
  options?: {
    query?: Partial<
      UseSuspenseQueryOptions<Awaited<ReturnType<typeof getCertificateSettings>>, TError, TData>
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseSuspenseQueryResult<TData, TError> & { queryKey: DataTag<QueryKey, TData, TError> } {
  const queryOptions = getGetCertificateSettingsSuspenseQueryOptions(options);

  const query = useSuspenseQuery(queryOptions, queryClient) as UseSuspenseQueryResult<
    TData,
    TError
  > & { queryKey: DataTag<QueryKey, TData, TError> };

  return withQueryKey(query, queryOptions.queryKey);
}

export const getPatchCertificateSettingsUrl = () => {
  return `/api/v1/certificates/settings`;
};

/**
 * @summary Change the certificate's settings by key, all or none
 */
export const patchCertificateSettings = async (
  settingsInputBody: SettingsInputBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<CertificatesSettings> => {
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
  return apiFetch<CertificatesSettings>(getPatchCertificateSettingsUrl(), {
    ...options,
    method: "PATCH",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(settingsInputBody),
  });
};

export const getPatchCertificateSettingsMutationKey = () => ["patchCertificateSettings"] as const;

export const getPatchCertificateSettingsMutationOptions = <
  TError = ErrorType<
    | PatchCertificateSettings401
    | PatchCertificateSettings403
    | PatchCertificateSettings409
    | PatchCertificateSettings422
    | PatchCertificateSettings500
    | PatchCertificateSettings501
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof patchCertificateSettings>>,
    TError,
    PatchCertificateSettingsMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof patchCertificateSettings>>,
  TError,
  PatchCertificateSettingsMutationVariables,
  TContext
> => {
  const mutationKey = getPatchCertificateSettingsMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof patchCertificateSettings>>,
    PatchCertificateSettingsMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return patchCertificateSettings(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type PatchCertificateSettingsMutationResult = NonNullable<
  Awaited<ReturnType<typeof patchCertificateSettings>>
>;
export type PatchCertificateSettingsMutationBody = SettingsInputBody;
export type PatchCertificateSettingsMutationError = ErrorType<
  | PatchCertificateSettings401
  | PatchCertificateSettings403
  | PatchCertificateSettings409
  | PatchCertificateSettings422
  | PatchCertificateSettings500
  | PatchCertificateSettings501
>;
export type PatchCertificateSettingsMutationVariables = { data: SettingsInputBody };

/**
 * @summary Change the certificate's settings by key, all or none
 */
export const usePatchCertificateSettings = <
  TError = ErrorType<
    | PatchCertificateSettings401
    | PatchCertificateSettings403
    | PatchCertificateSettings409
    | PatchCertificateSettings422
    | PatchCertificateSettings500
    | PatchCertificateSettings501
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof patchCertificateSettings>>,
      TError,
      PatchCertificateSettingsMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof patchCertificateSettings>>,
  TError,
  PatchCertificateSettingsMutationVariables,
  TContext
> => {
  return useMutation(getPatchCertificateSettingsMutationOptions(options), queryClient);
};
export const getSetCertificateSourceUrl = () => {
  return `/api/v1/certificates/source`;
};

/**
 * @summary Choose where the certificate comes from: lets-encrypt, other-ca or files
 */
export const setCertificateSource = async (
  sourceInputBody: SourceInputBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<CertificatesCertificate> => {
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
  return apiFetch<CertificatesCertificate>(getSetCertificateSourceUrl(), {
    ...options,
    method: "PUT",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(sourceInputBody),
  });
};

export const getSetCertificateSourceMutationKey = () => ["setCertificateSource"] as const;

export const getSetCertificateSourceMutationOptions = <
  TError = ErrorType<
    | SetCertificateSource401
    | SetCertificateSource403
    | SetCertificateSource409
    | SetCertificateSource422
    | SetCertificateSource500
    | SetCertificateSource501
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof setCertificateSource>>,
    TError,
    SetCertificateSourceMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof setCertificateSource>>,
  TError,
  SetCertificateSourceMutationVariables,
  TContext
> => {
  const mutationKey = getSetCertificateSourceMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof setCertificateSource>>,
    SetCertificateSourceMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return setCertificateSource(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type SetCertificateSourceMutationResult = NonNullable<
  Awaited<ReturnType<typeof setCertificateSource>>
>;
export type SetCertificateSourceMutationBody = SourceInputBody;
export type SetCertificateSourceMutationError = ErrorType<
  | SetCertificateSource401
  | SetCertificateSource403
  | SetCertificateSource409
  | SetCertificateSource422
  | SetCertificateSource500
  | SetCertificateSource501
>;
export type SetCertificateSourceMutationVariables = { data: SourceInputBody };

/**
 * @summary Choose where the certificate comes from: lets-encrypt, other-ca or files
 */
export const useSetCertificateSource = <
  TError = ErrorType<
    | SetCertificateSource401
    | SetCertificateSource403
    | SetCertificateSource409
    | SetCertificateSource422
    | SetCertificateSource500
    | SetCertificateSource501
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof setCertificateSource>>,
      TError,
      SetCertificateSourceMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof setCertificateSource>>,
  TError,
  SetCertificateSourceMutationVariables,
  TContext
> => {
  return useMutation(getSetCertificateSourceMutationOptions(options), queryClient);
};
export const getAcceptCertificateTermsUrl = () => {
  return `/api/v1/certificates/terms`;
};

/**
 * @summary Accept the CA's terms of service and get the certificate
 */
export const acceptCertificateTerms = async (
  termsInputBody: TermsInputBody,
  options?: Parameters<typeof apiFetch>[1],
): Promise<CertificatesCertificate> => {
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
  return apiFetch<CertificatesCertificate>(getAcceptCertificateTermsUrl(), {
    ...options,
    method: "POST",
    headers: { "Content-Type": "application/json", ...getHeaders(options?.headers) },
    body: JSON.stringify(termsInputBody),
  });
};

export const getAcceptCertificateTermsMutationKey = () => ["acceptCertificateTerms"] as const;

export const getAcceptCertificateTermsMutationOptions = <
  TError = ErrorType<
    | AcceptCertificateTerms401
    | AcceptCertificateTerms403
    | AcceptCertificateTerms409
    | AcceptCertificateTerms422
    | AcceptCertificateTerms500
    | AcceptCertificateTerms501
  >,
  TContext = unknown,
>(options?: {
  mutation?: UseMutationOptions<
    Awaited<ReturnType<typeof acceptCertificateTerms>>,
    TError,
    AcceptCertificateTermsMutationVariables,
    TContext
  >;
  request?: SecondParameter<typeof apiFetch>;
}): UseMutationOptions<
  Awaited<ReturnType<typeof acceptCertificateTerms>>,
  TError,
  AcceptCertificateTermsMutationVariables,
  TContext
> => {
  const mutationKey = getAcceptCertificateTermsMutationKey();
  const { mutation: mutationOptions, request: requestOptions } = options
    ? options.mutation && "mutationKey" in options.mutation && options.mutation.mutationKey
      ? options
      : { ...options, mutation: { ...options.mutation, mutationKey } }
    : { mutation: { mutationKey }, request: undefined };

  const mutationFn: MutationFunction<
    Awaited<ReturnType<typeof acceptCertificateTerms>>,
    AcceptCertificateTermsMutationVariables
  > = (props) => {
    const { data } = props ?? {};

    return acceptCertificateTerms(data, requestOptions);
  };

  return { mutationFn, ...mutationOptions };
};

export type AcceptCertificateTermsMutationResult = NonNullable<
  Awaited<ReturnType<typeof acceptCertificateTerms>>
>;
export type AcceptCertificateTermsMutationBody = TermsInputBody;
export type AcceptCertificateTermsMutationError = ErrorType<
  | AcceptCertificateTerms401
  | AcceptCertificateTerms403
  | AcceptCertificateTerms409
  | AcceptCertificateTerms422
  | AcceptCertificateTerms500
  | AcceptCertificateTerms501
>;
export type AcceptCertificateTermsMutationVariables = { data: TermsInputBody };

/**
 * @summary Accept the CA's terms of service and get the certificate
 */
export const useAcceptCertificateTerms = <
  TError = ErrorType<
    | AcceptCertificateTerms401
    | AcceptCertificateTerms403
    | AcceptCertificateTerms409
    | AcceptCertificateTerms422
    | AcceptCertificateTerms500
    | AcceptCertificateTerms501
  >,
  TContext = unknown,
>(
  options?: {
    mutation?: UseMutationOptions<
      Awaited<ReturnType<typeof acceptCertificateTerms>>,
      TError,
      AcceptCertificateTermsMutationVariables,
      TContext
    >;
    request?: SecondParameter<typeof apiFetch>;
  },
  queryClient?: QueryClient,
): UseMutationResult<
  Awaited<ReturnType<typeof acceptCertificateTerms>>,
  TError,
  AcceptCertificateTermsMutationVariables,
  TContext
> => {
  return useMutation(getAcceptCertificateTermsMutationOptions(options), queryClient);
};
