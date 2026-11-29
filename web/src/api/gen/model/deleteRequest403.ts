import type { DeleteRequest403Code } from "./deleteRequest403Code.ts";
import type { Problem } from "./problem.ts";

export type DeleteRequest403 = Problem & {
  code?: DeleteRequest403Code;
};
