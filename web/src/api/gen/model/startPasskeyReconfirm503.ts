import type { Problem } from "./problem.ts";
import type { StartPasskeyReconfirm503Code } from "./startPasskeyReconfirm503Code.ts";

export type StartPasskeyReconfirm503 = Problem & {
  code?: StartPasskeyReconfirm503Code;
  until?: string;
};
