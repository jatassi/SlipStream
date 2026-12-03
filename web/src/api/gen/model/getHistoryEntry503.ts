import type { GetHistoryEntry503Code } from "./getHistoryEntry503Code.ts";
import type { Problem } from "./problem.ts";

export type GetHistoryEntry503 = Problem & {
  code?: GetHistoryEntry503Code;
  until?: string;
};
