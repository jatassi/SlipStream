import type { Problem } from "./problem.ts";
import type { SetCertificateFiles503Code } from "./setCertificateFiles503Code.ts";

export type SetCertificateFiles503 = Problem & {
  code?: SetCertificateFiles503Code;
  until?: string;
};
