import type { GrabsConversionFailure } from "./grabsConversionFailure.ts";
import type { GrabsConversionStage } from "./grabsConversionStage.ts";

export interface GrabsConversion {
  conversionId: string;
  /** Why it failed; null unless it failed */
  failure: GrabsConversionFailure | null;
  stage: GrabsConversionStage;
}
