import type { Problem } from "./problem.ts";
import type { SetCertificateName503Code } from "./setCertificateName503Code.ts";

export type SetCertificateName503 = Problem & {
  code?: SetCertificateName503Code;
  until?: string;
};
