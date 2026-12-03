import type { GetCalendar503Code } from "./getCalendar503Code.ts";
import type { Problem } from "./problem.ts";

export type GetCalendar503 = Problem & {
  code?: GetCalendar503Code;
  until?: string;
};
