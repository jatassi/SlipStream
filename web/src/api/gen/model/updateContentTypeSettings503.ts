import type { Problem } from "./problem.ts";
import type { UpdateContentTypeSettings503Code } from "./updateContentTypeSettings503Code.ts";

export type UpdateContentTypeSettings503 = Problem & {
  code?: UpdateContentTypeSettings503Code;
  until?: string;
};
