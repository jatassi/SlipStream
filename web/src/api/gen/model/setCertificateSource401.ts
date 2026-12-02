import type { Problem } from "./problem.ts";
import type { SetCertificateSource401Code } from "./setCertificateSource401Code.ts";

export type SetCertificateSource401 = Problem & {
  code?: SetCertificateSource401Code;
};
