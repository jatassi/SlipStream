import type { DeleteRequests500Code } from "./deleteRequests500Code.ts";
import type { Problem } from "./problem.ts";

export type DeleteRequests500 = Problem & {
  code?: DeleteRequests500Code;
};
