import type { GetMemberSubtitles503Code } from "./getMemberSubtitles503Code.ts";
import type { Problem } from "./problem.ts";

export type GetMemberSubtitles503 = Problem & {
  code?: GetMemberSubtitles503Code;
  until?: string;
};
