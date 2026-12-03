import type { Problem } from "./problem.ts";
import type { UseAnotherPlexAccount503Code } from "./useAnotherPlexAccount503Code.ts";

export type UseAnotherPlexAccount503 = Problem & {
  code?: UseAnotherPlexAccount503Code;
  until?: string;
};
