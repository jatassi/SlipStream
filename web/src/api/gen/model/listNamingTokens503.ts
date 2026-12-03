import type { ListNamingTokens503Code } from "./listNamingTokens503Code.ts";
import type { Problem } from "./problem.ts";

export type ListNamingTokens503 = Problem & {
  code?: ListNamingTokens503Code;
  until?: string;
};
