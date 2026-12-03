import type { PatchCertificateSettings503Code } from "./patchCertificateSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type PatchCertificateSettings503 = Problem & {
  code?: PatchCertificateSettings503Code;
  until?: string;
};
