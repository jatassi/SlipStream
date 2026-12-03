import type { MakeDefaultRoot503Code } from "./makeDefaultRoot503Code.ts";
import type { Problem } from "./problem.ts";

export type MakeDefaultRoot503 = Problem & {
  code?: MakeDefaultRoot503Code;
  until?: string;
};
