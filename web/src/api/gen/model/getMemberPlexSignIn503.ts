import type { GetMemberPlexSignIn503Code } from "./getMemberPlexSignIn503Code.ts";
import type { Problem } from "./problem.ts";

export type GetMemberPlexSignIn503 = Problem & {
  code?: GetMemberPlexSignIn503Code;
  until?: string;
};
