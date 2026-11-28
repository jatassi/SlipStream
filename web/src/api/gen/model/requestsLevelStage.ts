import type { RequestsLevelStageStage } from "./requestsLevelStageStage.ts";

export interface RequestsLevelStage {
  key: string;
  label: string;
  stage: RequestsLevelStageStage;
}
