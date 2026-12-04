import type { ListMemberLibrarySort } from "./listMemberLibrarySort.ts";

export type ListMemberLibraryParams = {
  /**
   * Leave out for every Content Type Members can request
   * @maxLength 64
   */
  contentType?: string;
  /**
   * Words of the title
   * @maxLength 200
   */
  q?: string;
  sort?: ListMemberLibrarySort;
  /**
   * @minimum 1
   * @maximum 50
   */
  limit?: number;
  /**
   * @maxLength 200
   */
  cursor?: string;
};
