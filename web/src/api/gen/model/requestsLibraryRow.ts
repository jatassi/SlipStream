import type { RequestsStanding } from "./requestsStanding.ts";

export interface RequestsLibraryRow {
  addedAt: string;
  contentType: string;
  /** Cuts beyond the standard one that are ready to watch, such as Extended */
  cuts: string[];
  key: string;
  label: string;
  /**
   * null when the Work has none
   * @nullable
   */
  poster: string | null;
  standing: RequestsStanding;
  /**
   * null when the Work has none
   * @nullable
   */
  year: number | null;
}
