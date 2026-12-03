import type { GrabWaiting503Code } from "./grabWaiting503Code.ts";
import type { Problem } from "./problem.ts";

export type GrabWaiting503 = Problem & {
  code?: GrabWaiting503Code;
  until?: string;
};
