import type { ListRequestsView } from "./listRequestsView.ts";

export type ListRequestsParams = {
  view?: ListRequestsView;
  /**
   * Leave out for every Content Type
   * @maxLength 64
   */
  contentType?: string;
  /**
   * Leave out for every Account
   */
  account?: string;
  /**
   * @maxLength 200
   */
  cursor?: string;
};
