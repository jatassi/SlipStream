import type { Problem } from "./problem.ts";
import type { SendTestMail503Code } from "./sendTestMail503Code.ts";

export type SendTestMail503 = Problem & {
  code?: SendTestMail503Code;
  until?: string;
};
