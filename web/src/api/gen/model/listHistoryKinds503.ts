import type { ListHistoryKinds503Code } from "./listHistoryKinds503Code.ts";
import type { Problem } from "./problem.ts";

export type ListHistoryKinds503 = Problem & {
  code?: ListHistoryKinds503Code;
  until?: string;
};
