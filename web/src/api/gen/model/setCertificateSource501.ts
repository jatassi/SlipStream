import type { Problem } from "./problem.ts";
import type { SetCertificateSource501Code } from "./setCertificateSource501Code.ts";

export type SetCertificateSource501 = Problem & {
  code?: SetCertificateSource501Code;
};
