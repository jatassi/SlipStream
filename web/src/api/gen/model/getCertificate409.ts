import type { GetCertificate409Code } from "./getCertificate409Code.ts";
import type { Problem } from "./problem.ts";

export type GetCertificate409 = Problem & {
  code?: GetCertificate409Code;
};
