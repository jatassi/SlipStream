import type { TargetsProblemCode } from "./targetsProblemCode.ts";
import type { TargetsProblemFacts } from "./targetsProblemFacts.ts";

export interface TargetsProblem {
  code: TargetsProblemCode;
  /** What its words name, by key */
  facts: TargetsProblemFacts;
  /** The setting it is about, such as codec, or steps.addStereo for an After download choice */
  field: string;
}
