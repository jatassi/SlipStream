import type { GetHandoverPreview500Code } from "./getHandoverPreview500Code.ts";
import type { Problem } from "./problem.ts";

export type GetHandoverPreview500 = Problem & {
  code?: GetHandoverPreview500Code;
};
