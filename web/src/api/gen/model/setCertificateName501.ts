import type { Problem } from "./problem.ts";
import type { SetCertificateName501Code } from "./setCertificateName501Code.ts";

export type SetCertificateName501 = Problem & {
  code?: SetCertificateName501Code;
};
