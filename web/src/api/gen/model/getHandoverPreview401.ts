import type { GetHandoverPreview401Code } from "./getHandoverPreview401Code.ts";
import type { Problem } from "./problem.ts";

export type GetHandoverPreview401 = Problem & {
  code?: GetHandoverPreview401Code;
};
