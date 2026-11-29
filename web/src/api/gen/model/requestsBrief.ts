import type { RequestsBriefStage } from "./requestsBriefStage.ts";

export interface RequestsBrief {
  following: boolean;
  id: string;
  mine: boolean;
  stage: RequestsBriefStage;
}
