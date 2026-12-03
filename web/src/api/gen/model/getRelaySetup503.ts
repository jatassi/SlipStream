import type { GetRelaySetup503Code } from "./getRelaySetup503Code.ts";
import type { Problem } from "./problem.ts";

export type GetRelaySetup503 = Problem & {
  code?: GetRelaySetup503Code;
  until?: string;
};
