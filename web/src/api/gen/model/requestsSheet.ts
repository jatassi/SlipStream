import type { RequestsSheetItem } from "./requestsSheetItem.ts";
import type { RequestsSheetLevel } from "./requestsSheetLevel.ts";

export interface RequestsSheet {
  contentType: string;
  /** The Content Type's Works gain Items, so future means something */
  grows: boolean;
  /** Items in no level */
  items: RequestsSheetItem[];
  key: string;
  label: string;
  levels: RequestsSheetLevel[];
  /**
   * null while the Work isn't in the library
   * @nullable
   */
  workId: string | null;
}
