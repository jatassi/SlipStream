import type { Problem } from "./problem.ts";
import type { SetCertificateName500Code } from "./setCertificateName500Code.ts";

export type SetCertificateName500 = Problem & {
  code?: SetCertificateName500Code;
};
