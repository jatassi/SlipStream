import type { CreateRoot503Code } from "./createRoot503Code.ts";
import type { Problem } from "./problem.ts";

export type CreateRoot503 = Problem & {
  code?: CreateRoot503Code;
  until?: string;
};
