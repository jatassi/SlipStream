import type { GetTransferSettings503Code } from "./getTransferSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetTransferSettings503 = Problem & {
  code?: GetTransferSettings503Code;
  until?: string;
};
