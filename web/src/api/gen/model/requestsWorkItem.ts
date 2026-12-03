import type { RequestsBrief } from "./requestsBrief.ts";

export interface RequestsWorkItem {
  /** Cuts beyond the standard one that are ready to watch */
  cuts: string[];
  key: string;
  label: string;
  /** Ready to watch */
  playable: boolean;
  /**
   * null when unknown
   * @nullable
   */
  releaseDay: string | null;
  released: boolean;
  /** The Request naming it; null for none */
  request: RequestsBrief | null;
}
