import type { RequestsLibraryRow } from "./requestsLibraryRow.ts";

export interface RequestsLibraryPage {
  /** The cursor of the next page; absent on the last */
  next?: string;
  rows: RequestsLibraryRow[];
}
