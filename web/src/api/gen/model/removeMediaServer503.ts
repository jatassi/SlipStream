import type { Problem } from "./problem.ts";
import type { RemoveMediaServer503Code } from "./removeMediaServer503Code.ts";

export type RemoveMediaServer503 = Problem & {
  code?: RemoveMediaServer503Code;
  until?: string;
};
