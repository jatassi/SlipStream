import type { Problem } from "./problem.ts";
import type { SetCertificateName401Code } from "./setCertificateName401Code.ts";

export type SetCertificateName401 = Problem & {
  code?: SetCertificateName401Code;
};
