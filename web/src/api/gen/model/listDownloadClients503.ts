import type { ListDownloadClients503Code } from "./listDownloadClients503Code.ts";
import type { Problem } from "./problem.ts";

export type ListDownloadClients503 = Problem & {
  code?: ListDownloadClients503Code;
  until?: string;
};
