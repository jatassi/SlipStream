import type { Problem } from "./problem.ts";
import type { StartHandover403Code } from "./startHandover403Code.ts";

export type StartHandover403 = Problem & {
  code?: StartHandover403Code;
};
