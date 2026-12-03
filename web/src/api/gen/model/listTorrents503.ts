import type { ListTorrents503Code } from "./listTorrents503Code.ts";
import type { Problem } from "./problem.ts";

export type ListTorrents503 = Problem & {
  code?: ListTorrents503Code;
  until?: string;
};
