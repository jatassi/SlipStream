import type { ListTransferSpeeds503Code } from "./listTransferSpeeds503Code.ts";
import type { Problem } from "./problem.ts";

export type ListTransferSpeeds503 = Problem & {
  code?: ListTransferSpeeds503Code;
  until?: string;
};
