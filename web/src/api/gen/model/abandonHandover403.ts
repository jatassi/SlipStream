import type { AbandonHandover403Code } from "./abandonHandover403Code.ts";
import type { Problem } from "./problem.ts";

export type AbandonHandover403 = Problem & {
  code?: AbandonHandover403Code;
};
