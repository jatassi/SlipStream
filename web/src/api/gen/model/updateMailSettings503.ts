import type { Problem } from "./problem.ts";
import type { UpdateMailSettings503Code } from "./updateMailSettings503Code.ts";

export type UpdateMailSettings503 = Problem & {
  code?: UpdateMailSettings503Code;
  until?: string;
};
