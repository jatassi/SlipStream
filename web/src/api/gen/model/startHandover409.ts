import type { HandoverRefusal } from "./handoverRefusal.ts";
import type { Problem } from "./problem.ts";
import type { StartHandover409Code } from "./startHandover409Code.ts";

export type StartHandover409 = Problem & {
  code?: StartHandover409Code;
  refusal?: HandoverRefusal;
};
