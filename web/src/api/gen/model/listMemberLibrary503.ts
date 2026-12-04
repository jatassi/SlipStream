import type { ListMemberLibrary503Code } from "./listMemberLibrary503Code.ts";
import type { Problem } from "./problem.ts";

export type ListMemberLibrary503 = Problem & {
  code?: ListMemberLibrary503Code;
  until?: string;
};
