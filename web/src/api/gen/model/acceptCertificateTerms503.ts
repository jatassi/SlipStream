import type { AcceptCertificateTerms503Code } from "./acceptCertificateTerms503Code.ts";
import type { Problem } from "./problem.ts";

export type AcceptCertificateTerms503 = Problem & {
  code?: AcceptCertificateTerms503Code;
  until?: string;
};
