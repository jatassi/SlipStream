import type { Problem } from "./problem.ts";
import type { StartPlexSignIn503Code } from "./startPlexSignIn503Code.ts";

export type StartPlexSignIn503 = Problem & {
  code?: StartPlexSignIn503Code;
  until?: string;
};
