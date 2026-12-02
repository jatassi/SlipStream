import type { Problem } from "./problem.ts";
import type { SetCertificateFiles401Code } from "./setCertificateFiles401Code.ts";

export type SetCertificateFiles401 = Problem & {
  code?: SetCertificateFiles401Code;
};
