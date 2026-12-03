import type { GetAPIKey503Code } from "./getAPIKey503Code.ts";
import type { Problem } from "./problem.ts";

export type GetAPIKey503 = Problem & {
  code?: GetAPIKey503Code;
  until?: string;
};
