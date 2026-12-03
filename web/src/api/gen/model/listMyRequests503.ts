import type { ListMyRequests503Code } from "./listMyRequests503Code.ts";
import type { Problem } from "./problem.ts";

export type ListMyRequests503 = Problem & {
  code?: ListMyRequests503Code;
  until?: string;
};
