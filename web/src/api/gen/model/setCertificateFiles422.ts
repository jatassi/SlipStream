import type { Problem } from "./problem.ts";
import type { SetCertificateFiles422Code } from "./setCertificateFiles422Code.ts";
import type { SetCertificateFiles422Fact } from "./setCertificateFiles422Fact.ts";

export type SetCertificateFiles422 = Problem & {
  code?: SetCertificateFiles422Code;
  /** The names the certificate covers, for wrong-name */
  covers?: string[];
  fact?: SetCertificateFiles422Fact;
  /** The file the check failed on */
  path?: string;
};
