import type { GetCertificate403Code } from "./getCertificate403Code.ts";
import type { Problem } from "./problem.ts";

export type GetCertificate403 = Problem & {
  code?: GetCertificate403Code;
};
