import type { Problem } from "./problem.ts";
import type { UpdateIdentitySettings503Code } from "./updateIdentitySettings503Code.ts";

export type UpdateIdentitySettings503 = Problem & {
  code?: UpdateIdentitySettings503Code;
  until?: string;
};
