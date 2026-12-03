import type { ListReconcilingTorrents503Code } from "./listReconcilingTorrents503Code.ts";
import type { Problem } from "./problem.ts";

export type ListReconcilingTorrents503 = Problem & {
  code?: ListReconcilingTorrents503Code;
  until?: string;
};
