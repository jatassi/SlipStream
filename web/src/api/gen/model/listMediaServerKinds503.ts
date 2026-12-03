import type { ListMediaServerKinds503Code } from "./listMediaServerKinds503Code.ts";
import type { Problem } from "./problem.ts";

export type ListMediaServerKinds503 = Problem & {
  code?: ListMediaServerKinds503Code;
  until?: string;
};
