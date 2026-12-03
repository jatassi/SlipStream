import type { FinishPasskeyReconfirm503Code } from "./finishPasskeyReconfirm503Code.ts";
import type { Problem } from "./problem.ts";

export type FinishPasskeyReconfirm503 = Problem & {
  code?: FinishPasskeyReconfirm503Code;
  until?: string;
};
