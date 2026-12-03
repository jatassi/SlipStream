import type { ListTasks503Code } from "./listTasks503Code.ts";
import type { Problem } from "./problem.ts";

export type ListTasks503 = Problem & {
  code?: ListTasks503Code;
  until?: string;
};
