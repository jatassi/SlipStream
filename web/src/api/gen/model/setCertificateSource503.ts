import type { Problem } from "./problem.ts";
import type { SetCertificateSource503Code } from "./setCertificateSource503Code.ts";

export type SetCertificateSource503 = Problem & {
  code?: SetCertificateSource503Code;
  until?: string;
};
