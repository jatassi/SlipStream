import type { ListProfiles503Code } from "./listProfiles503Code.ts";
import type { Problem } from "./problem.ts";

export type ListProfiles503 = Problem & {
  code?: ListProfiles503Code;
  until?: string;
};
