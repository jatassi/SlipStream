import type { RequestsStanding } from "./requestsStanding.ts";

export interface RequestsFound {
  contentType: string;
  key: string;
  label: string;
  overview: string;
  /**
   * null when the catalog has none
   * @nullable
   */
  poster: string | null;
  standing: RequestsStanding;
  /**
   * null when the catalog has none
   * @nullable
   */
  year: number | null;
}
