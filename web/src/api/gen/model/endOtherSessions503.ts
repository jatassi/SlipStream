import type { EndOtherSessions503Code } from "./endOtherSessions503Code.ts";
import type { Problem } from "./problem.ts";

export type EndOtherSessions503 = Problem & {
  code?: EndOtherSessions503Code;
  until?: string;
};
