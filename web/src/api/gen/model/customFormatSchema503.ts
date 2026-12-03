import type { CustomFormatSchema503Code } from "./customFormatSchema503Code.ts";
import type { Problem } from "./problem.ts";

export type CustomFormatSchema503 = Problem & {
  code?: CustomFormatSchema503Code;
  until?: string;
};
