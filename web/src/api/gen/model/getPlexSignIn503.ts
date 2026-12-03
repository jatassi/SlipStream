import type { GetPlexSignIn503Code } from "./getPlexSignIn503Code.ts";
import type { Problem } from "./problem.ts";

export type GetPlexSignIn503 = Problem & {
  code?: GetPlexSignIn503Code;
  until?: string;
};
