import type { ListMyRequestsScope } from "./listMyRequestsScope.ts";
import type { ListMyRequestsSort } from "./listMyRequestsSort.ts";
import type { ListMyRequestsView } from "./listMyRequestsView.ts";

export type ListMyRequestsParams = {
  scope?: ListMyRequestsScope;
  view?: ListMyRequestsView;
  sort?: ListMyRequestsSort;
  /**
   * Leave out for every Content Type
   * @maxLength 64
   */
  contentType?: string;
  /**
   * @maxLength 200
   */
  cursor?: string;
};
