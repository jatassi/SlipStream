import type { PasteCustomFormats503Code } from "./pasteCustomFormats503Code.ts";
import type { Problem } from "./problem.ts";

export type PasteCustomFormats503 = Problem & {
  code?: PasteCustomFormats503Code;
  until?: string;
};
