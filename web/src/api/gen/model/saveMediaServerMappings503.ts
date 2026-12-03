import type { Problem } from "./problem.ts";
import type { SaveMediaServerMappings503Code } from "./saveMediaServerMappings503Code.ts";

export type SaveMediaServerMappings503 = Problem & {
  code?: SaveMediaServerMappings503Code;
  until?: string;
};
