import type { DeleteRequest500Code } from "./deleteRequest500Code.ts";
import type { Problem } from "./problem.ts";

export type DeleteRequest500 = Problem & {
  code?: DeleteRequest500Code;
};
