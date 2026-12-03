import type { GetHandoverPreview503Code } from "./getHandoverPreview503Code.ts";
import type { Problem } from "./problem.ts";

export type GetHandoverPreview503 = Problem & {
  code?: GetHandoverPreview503Code;
  until?: string;
};
