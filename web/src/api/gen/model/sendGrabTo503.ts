import type { Problem } from "./problem.ts";
import type { SendGrabTo503Code } from "./sendGrabTo503Code.ts";

export type SendGrabTo503 = Problem & {
  code?: SendGrabTo503Code;
  until?: string;
};
