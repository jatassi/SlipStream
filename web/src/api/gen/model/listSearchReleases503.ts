import type { ListSearchReleases503Code } from "./listSearchReleases503Code.ts";
import type { Problem } from "./problem.ts";

export type ListSearchReleases503 = Problem & {
  code?: ListSearchReleases503Code;
  until?: string;
};
