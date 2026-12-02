import type { Problem } from "./problem.ts";
import type { SetCertificateSource500Code } from "./setCertificateSource500Code.ts";

export type SetCertificateSource500 = Problem & {
  code?: SetCertificateSource500Code;
};
