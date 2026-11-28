import type { RequestsItemPick } from "./requestsItemPick.ts";
import type { RequestsPick } from "./requestsPick.ts";

export interface RequestsPicks {
  /** Items picked on their own. With no levels and no Items the Request is the whole Work */
  items: RequestsItemPick[];
  levels: RequestsPick[];
}
