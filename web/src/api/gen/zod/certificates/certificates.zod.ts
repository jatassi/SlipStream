import {
  CertificatesCertificate,
  CertificatesSettings,
  FilesInputBody,
  NameInputBody,
  SettingsInputBody,
  SourceInputBody,
  TermsInputBody,
} from "../slipStream.schemas.zod.ts";

/**
 * @summary Get the certificate for the UI and portal through the Relay Node: its name, source and stage
 */
export const GetCertificateResponse = CertificatesCertificate;

/**
 * @summary Use a certificate and key from files on the Controller, checked as they are saved
 */
export const SetCertificateFilesBody = FilesInputBody;

export const SetCertificateFilesResponse = CertificatesCertificate;

/**
 * @summary Set the domain name the certificate covers
 */
export const SetCertificateNameBody = NameInputBody;

export const SetCertificateNameResponse = CertificatesCertificate;

/**
 * @summary Get the certificate's settings
 */
export const GetCertificateSettingsResponse = CertificatesSettings;

/**
 * @summary Change the certificate's settings by key, all or none
 */
export const PatchCertificateSettingsBody = SettingsInputBody;

export const PatchCertificateSettingsResponse = CertificatesSettings;

/**
 * @summary Choose where the certificate comes from: lets-encrypt, other-ca or files
 */
export const SetCertificateSourceBody = SourceInputBody;

export const SetCertificateSourceResponse = CertificatesCertificate;

/**
 * @summary Accept the CA's terms of service and get the certificate
 */
export const AcceptCertificateTermsBody = TermsInputBody;

export const AcceptCertificateTermsResponse = CertificatesCertificate;
