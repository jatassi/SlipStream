export interface CertificatesTerms {
  /** The Admin accepted these terms */
  accepted: boolean;
  /** The ACME directory whose terms these are */
  directory: string;
  url: string;
}
