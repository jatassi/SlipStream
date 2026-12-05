import type { EditMyEmail401Code } from "./editMyEmail401Code.ts";
import type { Problem } from "./problem.ts";

export type EditMyEmail401 = Problem & {
  code?: EditMyEmail401Code;
};
