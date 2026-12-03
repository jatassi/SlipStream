import type { ListCustomFormats503Code } from "./listCustomFormats503Code.ts";
import type { Problem } from "./problem.ts";

export type ListCustomFormats503 = Problem & {
  code?: ListCustomFormats503Code;
  until?: string;
};
