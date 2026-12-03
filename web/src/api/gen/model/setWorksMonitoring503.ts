import type { Problem } from "./problem.ts";
import type { SetWorksMonitoring503Code } from "./setWorksMonitoring503Code.ts";

export type SetWorksMonitoring503 = Problem & {
  code?: SetWorksMonitoring503Code;
  until?: string;
};
