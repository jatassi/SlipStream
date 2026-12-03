import type { GetCertificateSettings503Code } from "./getCertificateSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetCertificateSettings503 = Problem & {
  code?: GetCertificateSettings503Code;
  until?: string;
};
