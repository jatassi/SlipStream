import type { Problem } from "./problem.ts";
import type { SetContentTypeEnabled503Code } from "./setContentTypeEnabled503Code.ts";

export type SetContentTypeEnabled503 = Problem & {
  code?: SetContentTypeEnabled503Code;
  until?: string;
};
