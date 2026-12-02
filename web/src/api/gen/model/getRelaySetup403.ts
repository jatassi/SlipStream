import type { GetRelaySetup403Code } from "./getRelaySetup403Code.ts";
import type { Problem } from "./problem.ts";

export type GetRelaySetup403 = Problem & {
  code?: GetRelaySetup403Code;
};
