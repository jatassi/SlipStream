import type { RequestsPick } from "./requestsPick.ts";

export interface RequestsItemPick {
  /** The level the Item sits in; null for a Content Type with no levels */
  in: RequestsPick | null;
  key: string;
  /** The catalog's words when the Request was made */
  label: string;
}
