import type { GetHandoverPreview404Code } from "./getHandoverPreview404Code.ts";
import type { Problem } from "./problem.ts";

export type GetHandoverPreview404 = Problem & {
  code?: GetHandoverPreview404Code;
};
