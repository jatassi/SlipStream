import type { DeleteRequest401Code } from "./deleteRequest401Code.ts";
import type { Problem } from "./problem.ts";

export type DeleteRequest401 = Problem & {
  code?: DeleteRequest401Code;
};
