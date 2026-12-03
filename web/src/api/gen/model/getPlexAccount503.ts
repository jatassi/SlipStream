import type { GetPlexAccount503Code } from "./getPlexAccount503Code.ts";
import type { Problem } from "./problem.ts";

export type GetPlexAccount503 = Problem & {
  code?: GetPlexAccount503Code;
  until?: string;
};
