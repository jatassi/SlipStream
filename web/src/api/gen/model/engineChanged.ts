import type { EngineProgress } from "./engineProgress.ts";

export interface EngineChanged {
  progress?: EngineProgress;
  run: string;
  state?: string;
}
