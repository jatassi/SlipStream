import type { MakeMediaServerAccount503Code } from "./makeMediaServerAccount503Code.ts";
import type { Problem } from "./problem.ts";

export type MakeMediaServerAccount503 = Problem & {
  code?: MakeMediaServerAccount503Code;
  until?: string;
};
