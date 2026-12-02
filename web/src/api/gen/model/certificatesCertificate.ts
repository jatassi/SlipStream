import type { CertificatesCertificateSource } from "./certificatesCertificateSource.ts";
import type { CertificatesCertificateStage } from "./certificatesCertificateStage.ts";
import type { CertificatesTerms } from "./certificatesTerms.ts";

export interface CertificatesCertificate {
  /** Why the last try failed and what to do; absent unless the stage is failed */
  cause?: string;
  /** Absent unless the source is files */
  certFile?: string;
  /** Whole days until notAfter; absent before a certificate is served */
  daysLeft?: number;
  /** The CA's ACME directory; absent unless the source is other-ca */
  directory?: string;
  /** The External Account Binding key ID; absent unless the CA needs one */
  eabKeyId?: string;
  /** Absent unless the source is files */
  keyFile?: string;
  /** The domain name the certificate covers; empty until it is set */
  name: string;
  /** When the served certificate expires; absent before one is served */
  notAfter?: string;
  /** When SlipStream tries again; absent unless a failed try waits */
  retryAt?: string;
  source: CertificatesCertificateSource;
  stage: CertificatesCertificateStage;
  /** The CA's terms of service; absent for files */
  terms?: CertificatesTerms;
}
