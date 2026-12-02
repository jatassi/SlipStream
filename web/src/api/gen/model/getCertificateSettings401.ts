import type { GetCertificateSettings401Code } from "./getCertificateSettings401Code.ts";
import type { Problem } from "./problem.ts";

export type GetCertificateSettings401 = Problem & {
  code?: GetCertificateSettings401Code;
};
