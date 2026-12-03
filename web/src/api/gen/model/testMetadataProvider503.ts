import type { Problem } from "./problem.ts";
import type { TestMetadataProvider503Code } from "./testMetadataProvider503Code.ts";

export type TestMetadataProvider503 = Problem & {
  code?: TestMetadataProvider503Code;
  until?: string;
};
