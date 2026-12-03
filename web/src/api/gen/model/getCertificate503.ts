import type { GetCertificate503Code } from "./getCertificate503Code.ts";
import type { Problem } from "./problem.ts";

export type GetCertificate503 = Problem & {
  code?: GetCertificate503Code;
  until?: string;
};
