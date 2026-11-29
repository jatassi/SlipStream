import type { ListRequests403Code } from "./listRequests403Code.ts";
import type { Problem } from "./problem.ts";

export type ListRequests403 = Problem & {
  code?: ListRequests403Code;
};
