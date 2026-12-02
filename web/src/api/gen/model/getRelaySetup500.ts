import type { GetRelaySetup500Code } from "./getRelaySetup500Code.ts";
import type { Problem } from "./problem.ts";

export type GetRelaySetup500 = Problem & {
  code?: GetRelaySetup500Code;
};
