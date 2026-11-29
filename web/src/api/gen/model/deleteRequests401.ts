import type { DeleteRequests401Code } from "./deleteRequests401Code.ts";
import type { Problem } from "./problem.ts";

export type DeleteRequests401 = Problem & {
  code?: DeleteRequests401Code;
};
