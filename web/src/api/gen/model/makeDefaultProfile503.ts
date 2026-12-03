import type { MakeDefaultProfile503Code } from "./makeDefaultProfile503Code.ts";
import type { Problem } from "./problem.ts";

export type MakeDefaultProfile503 = Problem & {
  code?: MakeDefaultProfile503Code;
  until?: string;
};
