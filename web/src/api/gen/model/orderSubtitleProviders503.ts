import type { OrderSubtitleProviders503Code } from "./orderSubtitleProviders503Code.ts";
import type { Problem } from "./problem.ts";

export type OrderSubtitleProviders503 = Problem & {
  code?: OrderSubtitleProviders503Code;
  until?: string;
};
