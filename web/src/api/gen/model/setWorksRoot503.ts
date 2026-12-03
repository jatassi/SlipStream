import type { Problem } from "./problem.ts";
import type { SetWorksRoot503Code } from "./setWorksRoot503Code.ts";

export type SetWorksRoot503 = Problem & {
  code?: SetWorksRoot503Code;
  until?: string;
};
