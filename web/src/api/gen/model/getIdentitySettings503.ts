import type { GetIdentitySettings503Code } from "./getIdentitySettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetIdentitySettings503 = Problem & {
  code?: GetIdentitySettings503Code;
  until?: string;
};
