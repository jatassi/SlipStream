import type { GetCertificate500Code } from "./getCertificate500Code.ts";
import type { Problem } from "./problem.ts";

export type GetCertificate500 = Problem & {
  code?: GetCertificate500Code;
};
