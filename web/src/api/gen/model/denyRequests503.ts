import type { DenyRequests503Code } from "./denyRequests503Code.ts";
import type { Problem } from "./problem.ts";

export type DenyRequests503 = Problem & {
  code?: DenyRequests503Code;
  until?: string;
};
