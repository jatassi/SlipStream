import type { ConfirmMediaServerIdentity503Code } from "./confirmMediaServerIdentity503Code.ts";
import type { Problem } from "./problem.ts";

export type ConfirmMediaServerIdentity503 = Problem & {
  code?: ConfirmMediaServerIdentity503Code;
  until?: string;
};
