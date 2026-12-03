import type { ListMetadataProviders503Code } from "./listMetadataProviders503Code.ts";
import type { Problem } from "./problem.ts";

export type ListMetadataProviders503 = Problem & {
  code?: ListMetadataProviders503Code;
  until?: string;
};
