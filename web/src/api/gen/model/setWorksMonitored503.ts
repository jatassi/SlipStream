import type { Problem } from "./problem.ts";
import type { SetWorksMonitored503Code } from "./setWorksMonitored503Code.ts";

export type SetWorksMonitored503 = Problem & {
  code?: SetWorksMonitored503Code;
  until?: string;
};
