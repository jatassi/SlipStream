import type { RequestsFound } from "./requestsFound.ts";

export interface RequestsSearchResults {
  /** Content Types whose catalog didn't respond */
  missing: string[];
  results: RequestsFound[];
}
