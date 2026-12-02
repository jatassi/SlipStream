import type { GetCertificate501Code } from "./getCertificate501Code.ts";
import type { Problem } from "./problem.ts";

export type GetCertificate501 = Problem & {
  code?: GetCertificate501Code;
};
