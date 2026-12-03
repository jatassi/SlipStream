import type { GetContentTypeRefresh503Code } from "./getContentTypeRefresh503Code.ts";
import type { Problem } from "./problem.ts";

export type GetContentTypeRefresh503 = Problem & {
  code?: GetContentTypeRefresh503Code;
  until?: string;
};
