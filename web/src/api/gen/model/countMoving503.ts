import type { CountMoving503Code } from "./countMoving503Code.ts";
import type { Problem } from "./problem.ts";

export type CountMoving503 = Problem & {
  code?: CountMoving503Code;
  until?: string;
};
