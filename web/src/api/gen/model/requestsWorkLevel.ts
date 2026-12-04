import type { RequestsWorkItem } from "./requestsWorkItem.ts";

export interface RequestsWorkLevel {
  aside: boolean;
  items: RequestsWorkItem[];
  key: string;
  label: string;
}
