import type { DismissSuggestion503Code } from "./dismissSuggestion503Code.ts";
import type { Problem } from "./problem.ts";

export type DismissSuggestion503 = Problem & {
  code?: DismissSuggestion503Code;
  until?: string;
};
