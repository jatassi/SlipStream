import type { RequestsItemRequest } from "./requestsItemRequest.ts";

export interface RequestsSheetItem {
  key: string;
  label: string;
  monitored: boolean;
  /** Ready to watch */
  playable: boolean;
  /**
   * null when unknown
   * @nullable
   */
  releaseDay: string | null;
  released: boolean;
  /** The active Request naming it; null for none */
  request: RequestsItemRequest | null;
}
