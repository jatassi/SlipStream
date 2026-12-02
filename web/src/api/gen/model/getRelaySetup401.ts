import type { GetRelaySetup401Code } from "./getRelaySetup401Code.ts";
import type { Problem } from "./problem.ts";

export type GetRelaySetup401 = Problem & {
  code?: GetRelaySetup401Code;
};
