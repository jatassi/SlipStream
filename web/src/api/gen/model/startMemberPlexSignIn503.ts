import type { Problem } from "./problem.ts";
import type { StartMemberPlexSignIn503Code } from "./startMemberPlexSignIn503Code.ts";

export type StartMemberPlexSignIn503 = Problem & {
  code?: StartMemberPlexSignIn503Code;
  until?: string;
};
