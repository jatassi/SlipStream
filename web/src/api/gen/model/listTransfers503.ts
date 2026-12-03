import type { ListTransfers503Code } from "./listTransfers503Code.ts";
import type { Problem } from "./problem.ts";

export type ListTransfers503 = Problem & {
  code?: ListTransfers503Code;
  until?: string;
};
