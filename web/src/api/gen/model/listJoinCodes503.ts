import type { ListJoinCodes503Code } from "./listJoinCodes503Code.ts";
import type { Problem } from "./problem.ts";

export type ListJoinCodes503 = Problem & {
  code?: ListJoinCodes503Code;
  until?: string;
};
