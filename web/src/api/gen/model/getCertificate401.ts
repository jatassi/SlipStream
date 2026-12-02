import type { GetCertificate401Code } from "./getCertificate401Code.ts";
import type { Problem } from "./problem.ts";

export type GetCertificate401 = Problem & {
  code?: GetCertificate401Code;
};
