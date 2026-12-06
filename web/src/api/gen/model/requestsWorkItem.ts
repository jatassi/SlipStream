import type { RequestsBrief } from "./requestsBrief.ts";

export interface RequestsWorkItem {
  /** The code its row leads with, such as S02E03, or its position when its type places none */
  code: string;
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
