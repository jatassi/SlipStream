import type { GetContentTypeSettings503Code } from "./getContentTypeSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetContentTypeSettings503 = Problem & {
  code?: GetContentTypeSettings503Code;
  until?: string;
};
