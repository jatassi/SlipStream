import type { LinkMediaServerUser503Code } from "./linkMediaServerUser503Code.ts";
import type { Problem } from "./problem.ts";

export type LinkMediaServerUser503 = Problem & {
  code?: LinkMediaServerUser503Code;
  until?: string;
};
