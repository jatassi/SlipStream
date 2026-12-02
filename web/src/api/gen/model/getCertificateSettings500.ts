import type { GetCertificateSettings500Code } from "./getCertificateSettings500Code.ts";
import type { Problem } from "./problem.ts";

export type GetCertificateSettings500 = Problem & {
  code?: GetCertificateSettings500Code;
};
