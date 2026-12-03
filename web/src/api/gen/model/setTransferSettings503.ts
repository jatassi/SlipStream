import type { Problem } from "./problem.ts";
import type { SetTransferSettings503Code } from "./setTransferSettings503Code.ts";

export type SetTransferSettings503 = Problem & {
  code?: SetTransferSettings503Code;
  until?: string;
};
