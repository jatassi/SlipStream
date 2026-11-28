import type { RequestsSheetItem } from "./requestsSheetItem.ts";

export interface RequestsSheetLevel {
  aside: boolean;
  items: RequestsSheetItem[];
  key: string;
  label: string;
}
