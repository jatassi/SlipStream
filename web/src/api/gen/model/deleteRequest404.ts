import type { DeleteRequest404Code } from "./deleteRequest404Code.ts";
import type { Problem } from "./problem.ts";

export type DeleteRequest404 = Problem & {
  code?: DeleteRequest404Code;
};
